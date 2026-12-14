package files

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"path"
	"sync"
	"testing"

	"github.com/spf13/afero"
)

// openCountingFs counts how many times each path is opened.
type openCountingFs struct {
	afero.Fs
	mu    sync.Mutex
	opens map[string]int
}

func (fs *openCountingFs) Open(name string) (afero.File, error) {
	fs.mu.Lock()
	fs.opens[path.Clean(name)]++
	fs.mu.Unlock()
	return fs.Fs.Open(name)
}

func newImageListingFs(tb testing.TB, images int) afero.Fs {
	tb.Helper()

	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 3, 2))); err != nil {
		tb.Fatal(err)
	}

	memFs := afero.NewMemMapFs()
	if err := memFs.Mkdir("/photos", 0o755); err != nil {
		tb.Fatal(err)
	}
	for n := range images {
		if err := afero.WriteFile(memFs, fmt.Sprintf("/photos/%03d.png", n), buf.Bytes(), 0o644); err != nil {
			tb.Fatal(err)
		}
	}
	// An image without an extension is only recognized from its header.
	if err := afero.WriteFile(memFs, "/photos/noext", buf.Bytes(), 0o644); err != nil {
		tb.Fatal(err)
	}
	return memFs
}

func TestReadListingImageResolutionOpensEachImageOnce(t *testing.T) {
	cfs := &openCountingFs{Fs: newImageListingFs(t, 3), opens: map[string]int{}}

	file, err := NewFileInfo(&FileOptions{
		Fs:         cfs,
		Path:       "/photos",
		Expand:     true,
		ReadHeader: true,
		CalcImgRes: true,
		Checker:    allowAllChecker{},
	})
	if err != nil {
		t.Fatal(err)
	}

	if got := len(file.Items); got != 4 {
		t.Fatalf("expected 4 items, got %d", got)
	}
	for _, item := range file.Items {
		if item.Type != "image" {
			t.Errorf("%s: type = %q, want image", item.Name, item.Type)
		}
		if item.Resolution == nil || item.Resolution.Width != 3 || item.Resolution.Height != 2 {
			t.Errorf("%s: resolution = %+v, want 3x2", item.Name, item.Resolution)
		}
		// One open to sniff the header and one to decode the image config.
		if got := cfs.opens[item.Path]; got != 2 {
			t.Errorf("%s: opened %d times, want 2", item.Name, got)
		}
	}
}

func BenchmarkReadListingImageResolution(b *testing.B) {
	memFs := newImageListingFs(b, 200)
	opts := &FileOptions{
		Fs:         memFs,
		Path:       "/photos",
		Expand:     true,
		ReadHeader: true,
		CalcImgRes: true,
		Checker:    allowAllChecker{},
	}

	b.ReportAllocs()
	for b.Loop() {
		if _, err := NewFileInfo(opts); err != nil {
			b.Fatal(err)
		}
	}
}
