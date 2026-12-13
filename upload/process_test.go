package upload_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/filesystem/memory"
	"github.com/ubgo/filesystem/upload"
)

// upper is a processor that upper-cases text and renames it.
func upper(_ context.Context, in upload.Info, body io.Reader) (io.Reader, upload.Info, error) {
	data, err := io.ReadAll(body)
	if err != nil {
		return nil, upload.Info{}, err
	}
	return strings.NewReader(strings.ToUpper(string(data))), upload.Info{Filename: "UPPER-" + in.Filename}, nil
}

func TestProcess(t *testing.T) {
	ctx := t.Context()
	disk := newDisk(t, memory.New())
	var inspected upload.Result
	p := upload.Policy{MaxSize: 32, Allowed: []string{"text/plain", "image/png"}, Process: upload.Processor(upper),
		Inspect: func(_ context.Context, _ *filesystem.Disk, r upload.Result) error { inspected = r; return nil }}

	res, err := upload.Receive(ctx, disk, strings.NewReader("hello"), "a.txt", p)
	if err != nil || res.Filename != "UPPER-a.txt" || res.Size != 5 || !reflect.DeepEqual(inspected, res) {
		t.Fatalf("processed = %+v, %v", res, err)
	}
	if got, _ := disk.ReadAll(ctx, res.Key); string(got) != "HELLO" {
		t.Fatalf("stored %q", got)
	}

	cases := map[string]struct {
		process upload.Processor
		code    filesystem.Code
	}{
		"refused output type": {func(_ context.Context, _ upload.Info, b io.Reader) (io.Reader, upload.Info, error) {
			return b, upload.Info{ContentType: "text/html"}, nil
		}, filesystem.CodeRejected},
		"processor error": {func(context.Context, upload.Info, io.Reader) (io.Reader, upload.Info, error) {
			return nil, upload.Info{}, filesystem.Errorf(filesystem.CodeRejected, "not a real photo")
		}, filesystem.CodeRejected},
		"output too large": {func(_ context.Context, in upload.Info, _ io.Reader) (io.Reader, upload.Info, error) {
			return strings.NewReader(strings.Repeat("x", 64)), in, nil
		}, filesystem.CodeTooLarge},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			q := p
			q.Process = c.process
			_, err := upload.Receive(ctx, disk, strings.NewReader("hello"), "a.txt", q)
			if filesystem.CodeOf(err) != c.code {
				t.Fatalf("err = %v, want %s", err, c.code)
			}
		})
	}
	if n := countKeys(t, disk); n != 1 {
		t.Fatalf("%d objects, want only the processed one", n)
	}

	// A processor keeping the name and type leaves both as detected.
	q := p
	q.Process = func(_ context.Context, _ upload.Info, b io.Reader) (io.Reader, upload.Info, error) {
		return b, upload.Info{}, nil
	}
	if res, err := upload.Receive(ctx, disk, strings.NewReader("hi"), "b.txt", q); err != nil || res.Filename != "b.txt" || !strings.HasPrefix(res.ContentType, "text/plain") {
		t.Fatalf("pass-through = %+v, %v", res, err)
	}
}

// A chunked upload is checked against the size the client declared by
// the bytes its chunks hold, not by the stored file a Process rewrote:
// a processor that grows or shrinks the file (an SVG sanitizer) keeps
// the upload, and one that pads a short upload to the declared size
// does not get it accepted.
func TestChunkedProcessChangesSize(t *testing.T) {
	pad := func(n int) upload.Processor {
		return func(_ context.Context, in upload.Info, b io.Reader) (io.Reader, upload.Info, error) {
			data, err := io.ReadAll(b)
			if err != nil {
				return nil, upload.Info{}, err
			}
			if len(data) < n {
				data = append(data, strings.Repeat("x", n-len(data))...)
			}
			return strings.NewReader(string(data[:n])), in, nil
		}
	}
	file := strings.Repeat("hello world\n", 10) // 120 bytes
	f := upload.DropzoneFields()
	for name, c := range map[string]struct {
		process  upload.Processor
		declared int64
		parts    []string
		code     int
		stored   int
	}{
		"grows":   {pad(200), 120, []string{file[:60], file[60:]}, http.StatusCreated, 200},
		"shrinks": {pad(50), 120, []string{file[:60], file[60:]}, http.StatusCreated, 50},
		"unread tail": {func(_ context.Context, in upload.Info, b io.Reader) (io.Reader, upload.Info, error) {
			return io.LimitReader(b, 10), in, nil
		}, 120, []string{file[:60], file[60:]}, http.StatusCreated, 10},
		"short padded":      {pad(120), 120, []string{file[:60]}, http.StatusBadRequest, 0},
		"short, no process": {nil, 120, []string{file[:60]}, http.StatusBadRequest, 0},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDisk(t, memory.New())
			p := upload.Policy{MaxSize: 1 << 10, Allowed: []string{"text/plain"}, Process: c.process}
			h := chunked(t, d, p, upload.ChunkedOptions{Staging: "chunks", Owner: byUser})
			var rec *httptest.ResponseRecorder
			for i, part := range c.parts {
				b, ct := chunkBody(t, f, "u", i, len(c.parts), c.declared, "notes.txt", part)
				rec = sendChunk(t, h, "u1", b, ct)
			}
			if rec.Code != c.code {
				t.Fatalf("last chunk = %d %s, want %d", rec.Code, rec.Body, c.code)
			}
			var stored []string
			for _, k := range listKeys(t, d, "") {
				if !strings.HasPrefix(k, "chunks/") {
					stored = append(stored, k)
				}
			}
			if c.stored == 0 {
				if len(stored) != 0 {
					t.Fatalf("refused upload left %v", stored)
				}
				return
			}
			if len(stored) != 1 {
				t.Fatalf("stored %v", stored)
			}
			if got, _ := d.ReadAll(t.Context(), stored[0]); len(got) != c.stored {
				t.Fatalf("stored %d bytes, want %d", len(got), c.stored)
			}
		})
	}
}
