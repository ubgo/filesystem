package upload_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ubgo/filesystem"
	"github.com/ubgo/filesystem/memory"
	"github.com/ubgo/filesystem/upload"
)

// admitLog is a Policy.Admit that records what it was asked and refuses
// every upload declaring more than room bytes with CodeQuotaExceeded, as
// a quota check would.
type admitLog struct {
	mu   sync.Mutex
	room int64
	seen []upload.Declared
}

func (a *admitLog) admit(_ context.Context, d upload.Declared) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.seen = append(a.seen, d)
	if d.Size > a.room {
		return filesystem.Errorf(filesystem.CodeQuotaExceeded, "%d bytes do not fit in %d", d.Size, a.room)
	}
	return nil
}

func (a *admitLog) calls() []upload.Declared {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]upload.Declared(nil), a.seen...)
}

// signCounter is a presigning driver that counts what it signs.
type signCounter struct {
	presigning
	mu    *sync.Mutex
	signs *int
	parts *int
}

func newSignCounter() signCounter {
	return signCounter{presigning: presigning{memory.New()}, mu: &sync.Mutex{}, signs: new(int), parts: new(int)}
}

func (s signCounter) Presign(ctx context.Context, key string, o filesystem.PresignOptions) (filesystem.SignedRequest, error) {
	s.mu.Lock()
	*s.signs++
	s.mu.Unlock()
	return s.presigning.Presign(ctx, key, o)
}

func (s signCounter) CreateMultipart(ctx context.Context, key string, o filesystem.WriteOptions) (string, error) {
	s.mu.Lock()
	*s.parts++
	s.mu.Unlock()
	return s.Driver.CreateMultipart(ctx, key, o)
}

func (s signCounter) counts() (int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return *s.signs, *s.parts
}

// Presign puts a well-formed request to Admit with what the client
// declared, and a refusal signs nothing and keeps its code and status.
func TestPresignAdmit(t *testing.T) {
	ctx := t.Context()
	drv := newSignCounter()
	d := newDisk(t, drv)
	log := &admitLog{room: 100}
	p := images
	p.Admit = log.admit

	if _, err := upload.Presign(ctx, d, upload.TicketRequest{Filename: "../trip/me.png", ContentType: "image/png", Size: 100}, p, time.Minute); err != nil {
		t.Fatal(err)
	}
	_, err := upload.Presign(ctx, d, upload.TicketRequest{Filename: "big.png", ContentType: "image/png", Size: 101}, p, time.Minute)
	wantCode(t, err, filesystem.CodeQuotaExceeded)
	if signs, _ := drv.counts(); signs != 1 {
		t.Fatalf("%d URLs signed, want only the admitted upload's", signs)
	}
	want := []upload.Declared{
		{Filename: "me.png", Path: "trip/me.png", ContentType: "image/png", Size: 100},
		{Filename: "big.png", Path: "big.png", ContentType: "image/png", Size: 101},
	}
	if got := log.calls(); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("Admit saw %+v, want %+v", got, want)
	}

	// A request the policy refuses on its face never reaches Admit.
	for _, req := range []upload.TicketRequest{
		{Filename: "a.png", ContentType: "image/png", Size: p.MaxSize + 1},
		{Filename: "a.html", ContentType: "text/html", Size: 1},
		{Filename: "a.php.png", ContentType: "image/png", Size: 1},
	} {
		if _, err := upload.Presign(ctx, d, req, p, time.Minute); err == nil {
			t.Fatalf("%+v was signed", req)
		}
	}
	if n := len(log.calls()); n != 2 {
		t.Errorf("Admit ran %d times, want 2", n)
	}

	// Over HTTP the refusal is the quota's status.
	h := upload.PresignHandler(d, p, time.Minute)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodPost, "/", strings.NewReader(`{"filename":"big.png","content_type":"image/png","size":500}`)))
	if rec.Code != http.StatusInsufficientStorage || !strings.Contains(rec.Body.String(), "quota_exceeded") {
		t.Fatalf("handler = %d %s", rec.Code, rec.Body)
	}
	if signs, _ := drv.counts(); signs != 1 {
		t.Fatalf("%d URLs signed after the handler's refusal", signs)
	}
}

// chunkBodyTyped is chunkBody with the file part's declared Content-Type.
func chunkBodyTyped(t *testing.T, fields upload.ChunkFields, id string, index, total int, size int64, filename, contentType, data string) (io.Reader, string) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range map[string]string{fields.UploadID: id, fields.Index: fmt.Sprint(index), fields.Total: fmt.Sprint(total), fields.TotalSize: fmt.Sprint(size)} {
		_ = mw.WriteField(k, v)
	}
	h := textproto.MIMEHeader{}
	h.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q; filename=%q`, fields.File, filename))
	h.Set("Content-Type", contentType)
	w, _ := mw.CreatePart(h)
	_, _ = io.WriteString(w, data)
	_ = mw.Close()
	return &buf, mw.FormDataContentType()
}

// A chunked upload is put to Admit once, when its first chunk opens it,
// with the declared total size; a refusal stages nothing and leaves the
// owner's index as it was, so it takes no MaxUploadsPerOwner slot.
func TestChunkedAdmit(t *testing.T) {
	staging := newDisk(t, memory.New())
	dest := newDisk(t, memory.New())
	log := &admitLog{room: 40}
	p := images
	p.Admit = log.admit
	h := chunked(t, dest, p, upload.ChunkedOptions{Staging: "chunks", StagingDisk: staging, Owner: byUser, MaxUploadsPerOwner: 2})
	f := upload.DropzoneFields()
	file := pngData + strings.Repeat("-", 10) // 30 bytes, in two chunks

	// A refused first upload: nothing staged at all, no index.
	b, ct := chunkBodyTyped(t, f, "huge", 0, 2, 41, "trip/huge.png", "image/png", pngData)
	if rec := sendChunk(t, h, "u1", b, ct); rec.Code != http.StatusInsufficientStorage || !strings.Contains(rec.Body.String(), "quota_exceeded") {
		t.Fatalf("over the room = %d %s", rec.Code, rec.Body)
	}
	if keys := listKeys(t, staging, ""); len(keys) != 0 {
		t.Fatalf("a refused upload staged %v", keys)
	}

	// An admitted upload takes one of the owner's two slots; its second chunk is
	// not put to Admit again.
	b, ct = chunkBodyTyped(t, f, "fits", 0, 2, int64(len(file)), "fits.png", "image/png", file[:20])
	if rec := sendChunk(t, h, "u1", b, ct); rec.Code != http.StatusOK {
		t.Fatalf("first chunk = %d %s", rec.Code, rec.Body)
	}
	before := listKeys(t, staging, "")
	index := readIndex(t, staging, before)

	// A refused upload while it is in progress changes nothing in staging:
	// not the index, not the other upload's chunks.
	b, ct = chunkBodyTyped(t, f, "huge2", 1, 2, 41, "huge2.png", "image/png", "x")
	if rec := sendChunk(t, h, "u1", b, ct); rec.Code != http.StatusInsufficientStorage {
		t.Fatalf("second refused upload = %d %s", rec.Code, rec.Body)
	}
	if after := listKeys(t, staging, ""); fmt.Sprint(after) != fmt.Sprint(before) {
		t.Fatalf("staging changed from %v to %v", before, after)
	}
	if got := readIndex(t, staging, before); got != index {
		t.Fatalf("owner index changed from %s to %s", index, got)
	}

	b, ct = chunkBodyTyped(t, f, "fits", 1, 2, int64(len(file)), "fits.png", "image/png", file[20:])
	if rec := sendChunk(t, h, "u1", b, ct); rec.Code != http.StatusCreated {
		t.Fatalf("completing chunk = %d %s", rec.Code, rec.Body)
	}
	want := []upload.Declared{
		{Filename: "huge.png", Path: "trip/huge.png", ContentType: "image/png", Size: 41},
		{Filename: "fits.png", Path: "fits.png", ContentType: "image/png", Size: int64(len(file))},
		{Filename: "huge2.png", Path: "huge2.png", ContentType: "image/png", Size: 41},
	}
	if got := log.calls(); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("Admit saw %+v, want %+v", got, want)
	}
	if keys := listKeys(t, staging, ""); len(keys) != 0 {
		t.Errorf("staging after the upload = %v", keys)
	}
	if n := countKeys(t, dest); n != 1 {
		t.Errorf("%d stored files, want 1", n)
	}
}

// readIndex returns the owner index among keys (the one .json beside the
// owners' directories), "" when there is none.
func readIndex(t *testing.T, d *filesystem.Disk, keys []string) string {
	t.Helper()
	for _, k := range keys {
		if strings.HasSuffix(k, ".json") && !strings.HasSuffix(k, "manifest.json") {
			rc, err := d.Read(t.Context(), k)
			if err != nil {
				t.Fatal(err)
			}
			b, err := io.ReadAll(rc)
			_ = rc.Close()
			if err != nil {
				t.Fatal(err)
			}
			return string(b)
		}
	}
	return ""
}

// The Uppy create step puts a declared size to Admit; a request without
// one is not asked about, as Uppy's own client sends none.
func TestUppyCreateAdmit(t *testing.T) {
	drv := newSignCounter()
	d := newDisk(t, drv)
	log := &admitLog{room: 100}
	p := images
	p.Admit = log.admit
	c := uppyClient{t, upload.Uppy(d, p, upload.UppyOptions{})}

	if rec := c.call(http.MethodPost, "/multipart", `{"filename":"big.png","type":"image/png","size":101}`); rec.Code != http.StatusInsufficientStorage || !strings.Contains(rec.Body.String(), "quota_exceeded") {
		t.Fatalf("over the room = %d %s", rec.Code, rec.Body)
	}
	if _, parts := drv.counts(); parts != 0 {
		t.Fatalf("%d multipart uploads created for a refused create", parts)
	}
	for _, body := range []string{
		`{"filename":"a.png","type":"image/png","size":100}`,
		`{"filename":"a.png","type":"image/png"}`,
	} {
		if rec := c.call(http.MethodPost, "/multipart", body); rec.Code != http.StatusOK {
			t.Fatalf("%s = %d %s", body, rec.Code, rec.Body)
		}
	}
	// A declared size is held to the policy's limits before Admit.
	for _, body := range []string{
		fmt.Sprintf(`{"filename":"a.png","type":"image/png","size":%d}`, p.MaxSize+1),
		`{"filename":"a.png","type":"image/png","size":-1}`,
	} {
		if rec := c.call(http.MethodPost, "/multipart", body); rec.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("%s = %d %s", body, rec.Code, rec.Body)
		}
	}
	small := p
	small.MinSize = 10
	cs := uppyClient{t, upload.Uppy(d, small, upload.UppyOptions{})}
	if rec := cs.call(http.MethodPost, "/multipart", `{"filename":"a.png","type":"image/png","size":5}`); rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("under MinSize = %d %s", rec.Code, rec.Body)
	}
	want := []upload.Declared{
		{Filename: "big.png", Path: "big.png", ContentType: "image/png", Size: 101},
		{Filename: "a.png", Path: "a.png", ContentType: "image/png", Size: 100},
	}
	if got := log.calls(); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("Admit saw %+v, want %+v", got, want)
	}
	if _, parts := drv.counts(); parts != 2 {
		t.Errorf("%d multipart uploads created, want the 2 admitted", parts)
	}
}
