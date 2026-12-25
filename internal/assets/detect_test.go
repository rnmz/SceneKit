package assets

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeImage(t *testing.T, dir, name string, encode func(*bytes.Buffer) error) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 3, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := encode(&buf); err != nil {
		t.Fatalf("encode %s: %v", name, err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}

func TestDetectImages(t *testing.T) {
	dir := t.TempDir()
	pngPath := writeImage(t, dir, "pic.png", func(b *bytes.Buffer) error { return png.Encode(b, image.NewRGBA(image.Rect(0, 0, 3, 2))) })
	jpgPath := writeImage(t, dir, "pic.jpg", func(b *bytes.Buffer) error {
		return jpeg.Encode(b, image.NewRGBA(image.Rect(0, 0, 4, 5)), nil)
	})
	gifPath := writeImage(t, dir, "pic.gif", func(b *bytes.Buffer) error {
		return gif.Encode(b, image.NewRGBA(image.Rect(0, 0, 2, 2)), nil)
	})
	for path, want := range map[string]struct {
		mime   string
		width  int
		height int
	}{
		pngPath: {"image/png", 3, 2},
		jpgPath: {"image/jpeg", 4, 5},
		gifPath: {"image/gif", 2, 2},
	} {
		detected, err := DetectFile(path)
		if err != nil {
			t.Fatalf("detect %s: %v", path, err)
		}
		if detected.Kind != "image" || detected.Mime != want.mime || detected.Width != want.width || detected.Height != want.height {
			t.Fatalf("unexpected detection for %s: %+v", path, detected)
		}
	}

	webp := make([]byte, 30)
	copy(webp[0:], "RIFF")
	binary.LittleEndian.PutUint32(webp[4:], 22)
	copy(webp[8:], "WEBP")
	copy(webp[12:], "VP8X")
	binary.LittleEndian.PutUint32(webp[16:], 10)
	w := 99
	h := 49
	webp[24] = byte(w)
	webp[25] = byte(w >> 8)
	webp[26] = byte(w >> 16)
	webp[27] = byte(h)
	webp[28] = byte(h >> 8)
	webp[29] = byte(h >> 16)
	webpPath := filepath.Join(dir, "pic.webp")
	if err := os.WriteFile(webpPath, webp, 0o644); err != nil {
		t.Fatalf("write webp: %v", err)
	}
	detected, err := DetectFile(webpPath)
	if err != nil {
		t.Fatalf("detect webp: %v", err)
	}
	if detected.Width != 100 || detected.Height != 50 || detected.Mime != "image/webp" {
		t.Fatalf("unexpected webp detection: %+v", detected)
	}
}

func TestDetectAudioVideoAndFont(t *testing.T) {
	dir := t.TempDir()
	cases := map[string][]byte{
		"a.mp3":  append([]byte("ID3"), make([]byte, 32)...),
		"a.wav":  append([]byte("RIFF\x24\x00\x00\x00WAVE"), make([]byte, 32)...),
		"a.ogg":  append([]byte("OggS"), make([]byte, 32)...),
		"v.mp4":  append([]byte{0, 0, 0, 24}, append([]byte("ftypisom"), make([]byte, 32)...)...),
		"v.webm": append([]byte{0x1A, 0x45, 0xDF, 0xA3}, make([]byte, 32)...),
	}
	want := map[string]struct{ kind, mime string }{
		"a.mp3":  {"audio", "audio/mpeg"},
		"a.wav":  {"audio", "audio/wav"},
		"a.ogg":  {"audio", "audio/ogg"},
		"v.mp4":  {"video", "video/mp4"},
		"v.webm": {"video", "video/webm"},
	}
	for name, data := range cases {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
		detected, err := DetectFile(path)
		if err != nil {
			t.Fatalf("detect %s: %v", name, err)
		}
		if detected.Kind != want[name].kind || detected.Mime != want[name].mime {
			t.Fatalf("unexpected detection for %s: %+v", name, detected)
		}
	}

	ttf := make([]byte, 28)
	binary.BigEndian.PutUint32(ttf[0:], 0x00010000)
	binary.BigEndian.PutUint16(ttf[4:], 1)
	ttfPath := filepath.Join(dir, "font.ttf")
	if err := os.WriteFile(ttfPath, ttf, 0o644); err != nil {
		t.Fatalf("write ttf: %v", err)
	}
	detected, err := DetectFile(ttfPath)
	if err != nil {
		t.Fatalf("detect ttf: %v", err)
	}
	if detected.Kind != "font" || detected.Mime != "font/ttf" {
		t.Fatalf("unexpected font detection: %+v", detected)
	}
}

func TestDetectRejectsUnsupportedCorruptAndOversized(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, data []byte) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
		return path
	}
	if _, err := DetectFile(write("note.txt", []byte("hello"))); !errors.Is(err, ErrUnsupportedMedia) {
		t.Fatalf("expected unsupported media, got %v", err)
	}
	if _, err := DetectFile(write("fake.png", []byte("\xff\xd8\xff\xe0jpegdata"))); !errors.Is(err, ErrCorruptMedia) {
		t.Fatalf("expected corrupt media for mismatched magic, got %v", err)
	}
	if _, err := DetectFile(write("empty.png", nil)); !errors.Is(err, ErrCorruptMedia) {
		t.Fatalf("expected corrupt media for empty file, got %v", err)
	}
	if _, err := DetectFile(write("bad.ttf", append([]byte("OTTO"), make([]byte, 32)...))); !errors.Is(err, ErrUnsupportedMedia) {
		t.Fatalf("expected unsupported OpenType, got %v", err)
	}

	huge := filepath.Join(dir, "huge.ttf")
	f, err := os.Create(huge)
	if err != nil {
		t.Fatalf("create huge: %v", err)
	}
	if err := f.Truncate(MaxFontBytes + 1); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	_ = f.Close()
	if _, err := DetectFile(huge); !errors.Is(err, ErrMediaTooLarge) {
		t.Fatalf("expected media too large, got %v", err)
	}

	// Valid PNG signature and IHDR with dimensions above the limit.
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:], 20000)
	binary.BigEndian.PutUint32(ihdr[4:], 10)
	ihdr[8] = 8
	ihdr[9] = 2
	chunk := append([]byte("IHDR"), ihdr...)
	crc := crc32.ChecksumIEEE(chunk)
	var buf bytes.Buffer
	buf.Write([]byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A})
	binary.Write(&buf, binary.BigEndian, uint32(13))
	buf.Write(chunk)
	binary.Write(&buf, binary.BigEndian, crc)
	wide := write("wide.png", buf.Bytes())
	if _, err := DetectFile(wide); !errors.Is(err, ErrUnsupportedMedia) {
		t.Fatalf("expected dimension limit rejection, got %v", err)
	}
}

func TestRegistryHandlerServesOnlyRegisteredAssets(t *testing.T) {
	root := t.TempDir()
	images := filepath.Join(root, "assets", "images")
	if err := os.MkdirAll(images, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	payload := []byte("png-bytes")
	if err := os.WriteFile(filepath.Join(images, "a.png"), payload, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	registry := NewRegistry()
	registry.RegisterWorkspace("ws1", root, map[string]MediaRecord{
		"a1": {RelPath: "assets/images/a.png", Mime: "image/png"},
	})
	fallbackCalls := 0
	handler := registry.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fallbackCalls++
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("fallback"))
	}))

	handle, err := registry.Handle("ws1", "a1")
	if err != nil || handle != "/scenekit-assets/ws1/a1" {
		t.Fatalf("unexpected handle %q err %v", handle, err)
	}
	req := httptest.NewRequest(http.MethodGet, handle, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !bytes.Equal(rec.Body.Bytes(), payload) {
		t.Fatalf("unexpected asset response: %d %q", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Content-Type") != "image/png" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing security headers: %v", rec.Header())
	}

	// Unknown asset and traversal attempts return 404, never fallback or disk.
	for _, path := range []string{
		"/scenekit-assets/ws1/unknown",
		"/scenekit-assets/ws2/a1",
		"/scenekit-assets/ws1/..%2F..%2Fsecret",
		"/scenekit-assets/ws1/a1/extra",
		"/scenekit-assets//a1",
	} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 for %s, got %d", path, rec.Code)
		}
	}
	req = httptest.NewRequest(http.MethodPost, handle, nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for POST, got %d", rec.Code)
	}

	// Non-media paths delegate to the embedded frontend handler.
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "fallback" || fallbackCalls != 1 {
		t.Fatalf("fallback was not used: %d %q calls=%d", rec.Code, rec.Body.String(), fallbackCalls)
	}

	// Closing the workspace invalidates handles.
	registry.RemoveWorkspace("ws1")
	req = httptest.NewRequest(http.MethodGet, handle, nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 after workspace close, got %d", rec.Code)
	}
}

func TestRegistryRejectsMissingAndEscapedFiles(t *testing.T) {
	root := t.TempDir()
	registry := NewRegistry()
	registry.RegisterWorkspace("ws1", root, map[string]MediaRecord{
		"missing": {RelPath: "assets/images/missing.png", Mime: "image/png"},
		"escape":  {RelPath: "../secret.png", Mime: "image/png"},
	})
	if _, err := registry.Handle("ws1", "missing"); !errors.Is(err, ErrMissingAsset) {
		t.Fatalf("expected missing asset error, got %v", err)
	}
	if _, err := registry.Handle("ws1", "escape"); !errors.Is(err, ErrMissingAsset) {
		t.Fatalf("expected escaped asset rejection, got %v", err)
	}
	registry.Register("ws1", root, "badid/../x", "assets/images/x.png", "image/png")
	if _, err := registry.Handle("ws1", "badid/../x"); !errors.Is(err, ErrMissingAsset) {
		t.Fatalf("expected invalid id rejection, got %v", err)
	}
	if strings.Contains(MediaURLPrefix, "..") {
		t.Fatal("unexpected media prefix")
	}
}
