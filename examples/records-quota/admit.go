package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/filesystem/records"
	"github.com/ubgo/filesystem/records/quota"
	"github.com/ubgo/filesystem/upload"
)

// admitTenant is the free-plan scope of the early-refusal demo, apart so
// the other parts' usage does not show.
const admitTenant = "free-admit"

// stagingDir holds the chunks of uploads in progress, on the Store's disk.
const stagingDir = "chunks"

// scopeKey carries the signed-in user's scope on a request's context, as
// an authentication middleware would put it there.
type scopeKey struct{}

// withScope returns ctx carrying scope.
func withScope(ctx context.Context, scope string) context.Context {
	return context.WithValue(ctx, scopeKey{}, scope)
}

// scopeOf is the scope a middleware put on ctx; "" when none did, which
// the LimitFunc refuses like any scope without a plan.
func scopeOf(ctx context.Context) string {
	s, _ := ctx.Value(scopeKey{}).(string)
	return s
}

// admitPolicy is textPolicy that refuses, from the size the client
// declares, an upload that cannot fit in its scope's quota, before any
// byte of it is staged or signed. Fits only reads; the charge when the
// file is recorded still decides.
// ds:def id=admitpolicy-k7w3p9dx
func admitPolicy(s *records.Store, q *quota.Plugin) upload.Policy {
	p := textPolicy
	p.Admit = func(ctx context.Context, d upload.Declared) error {
		return q.Fits(ctx, s, scopeOf(ctx), d.Size)
	}
	return p
}

// chunkedEndpoint is a chunked upload endpoint (Dropzone, resumable.js)
// with admitPolicy: each upload is put to the quota when its first chunk
// arrives, and a stored file is recorded in its scope.
// ds:def id=chunkedendpoint-r2m8v4qe
func chunkedEndpoint(s *records.Store, q *quota.Plugin) (http.Handler, error) {
	disk, err := s.Disks().Disk(diskName)
	if err != nil {
		return nil, err
	}
	return upload.Chunked(disk, admitPolicy(s, q), upload.ChunkedOptions{
		Staging: stagingDir,
		Owner:   func(r *http.Request) (string, error) { return scopeOf(r.Context()), nil },
		OnStored: func(ctx context.Context, _ *http.Request, f upload.Result) error {
			_, err := s.CreateFile(ctx, records.NewFile{
				Scope: scopeOf(ctx), Disk: diskName, Key: f.Key, Filename: f.Filename,
				ContentType: f.ContentType, Size: f.Size, SHA256: f.SHA256,
			})
			return err
		},
	})
}

// sendFile posts body to h as a one-chunk Dropzone upload of scope that
// declares size bytes, and returns the response.
func sendFile(ctx context.Context, h http.Handler, scope, id string, size int64, body string) (*httptest.ResponseRecorder, error) {
	f := upload.DropzoneFields()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for _, kv := range [][2]string{{f.UploadID, id}, {f.Index, "0"}, {f.Total, "1"}, {f.TotalSize, strconv.FormatInt(size, 10)}} {
		if err := mw.WriteField(kv[0], kv[1]); err != nil {
			return nil, err
		}
	}
	w, err := mw.CreateFormFile(f.File, "note.txt")
	if err != nil {
		return nil, err
	}
	if _, err := io.WriteString(w, body); err != nil {
		return nil, err
	}
	if err := mw.Close(); err != nil {
		return nil, err
	}
	req := httptest.NewRequestWithContext(withScope(ctx, scope), http.MethodPost, "/uploads/chunks", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec, nil
}

// staged counts what waits in the staging directory.
func staged(ctx context.Context, s *records.Store) (int, error) {
	disk, err := s.Disks().Disk(diskName)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, err := range disk.List(ctx, stagingDir, filesystem.ListOptions{Recursive: true}) {
		if err != nil {
			return 0, err
		}
		n++
	}
	return n, nil
}

// admitDemo fills a free-plan scope to 10 of 25 bytes, then sends one
// upload that declares more than the 15 bytes left (refused before
// anything is staged) and one that fits.
func admitDemo(ctx context.Context, w io.Writer, s *records.Store, q *quota.Plugin) error {
	if _, err := uploadWithRetry(ctx, s, admitTenant, "0123456789"); err != nil {
		return err
	}
	h, err := chunkedEndpoint(s, q)
	if err != nil {
		return err
	}
	rec, err := sendFile(ctx, h, admitTenant, "big-note", 20, "twenty bytes of text")
	if err != nil {
		return err
	}
	n, err := staged(ctx, s)
	if err != nil {
		return err
	}
	var refusal upload.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &refusal); err != nil {
		return err
	}
	fmt.Fprintf(w, "declared 20 with 15 left: %d %s, %d objects staged\n", rec.Code, refusal.Code, n)
	if rec, err = sendFile(ctx, h, admitTenant, "small-note", 10, "ten bytes!"); err != nil {
		return err
	}
	line, err := usageLine(ctx, s, q, admitTenant)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "declared 10:           %d, %s\n", rec.Code, line)
	return nil
}
