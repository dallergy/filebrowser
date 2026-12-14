package fbhttp

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/asdine/storm/v3"

	"github.com/filebrowser/filebrowser/v2/settings"
	"github.com/filebrowser/filebrowser/v2/storage/bolt"
)

func TestStaticHandlerJSContentEncoding(t *testing.T) {
	t.Parallel()

	const script = "console.log('hello');"

	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	if _, err := zw.Write([]byte(script)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	// The .br content does not need to be real Brotli: the handler streams it
	// as stored, so a marker is enough to tell which copy was served.
	const brMarker = "brotli-bytes"
	assets := fstest.MapFS{
		"assets/app.js":     {Data: []byte(script)},
		"assets/app.js.gz":  {Data: gz.Bytes()},
		"assets/app.js.br":  {Data: []byte(brMarker)},
		"assets/old.js":     {Data: []byte(script)},
		"assets/old.js.gz":  {Data: gz.Bytes()},
		"public/index.html": {Data: []byte("<html></html>")},
		"assets/missing.js": {Data: []byte(script)},
	}

	db, err := storm.Open(filepath.Join(t.TempDir(), "db"))
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	store, err := bolt.NewStorage(db)
	if err != nil {
		t.Fatalf("failed to get storage: %v", err)
	}
	if err := store.Settings.Save(&settings.Settings{Key: []byte("key")}); err != nil {
		t.Fatalf("failed to save settings: %v", err)
	}

	_, static := getStaticHandlers(store, &settings.Server{}, assets)

	testCases := map[string]struct {
		path           string
		acceptEncoding string
		wantStatus     int
		wantEncoding   string
		wantBody       string
	}{
		"brotli preferred when accepted": {
			path: "/static/assets/app.js", acceptEncoding: "gzip, deflate, br, zstd",
			wantStatus: http.StatusOK, wantEncoding: "br", wantBody: brMarker,
		},
		"brotli refused with q=0 falls back to gzip": {
			path: "/static/assets/app.js", acceptEncoding: "gzip, br;q=0",
			wantStatus: http.StatusOK, wantEncoding: "gzip", wantBody: gz.String(),
		},
		"gzip only": {
			path: "/static/assets/app.js", acceptEncoding: "gzip",
			wantStatus: http.StatusOK, wantEncoding: "gzip", wantBody: gz.String(),
		},
		"no encoding decompresses gzip": {
			path:       "/static/assets/app.js",
			wantStatus: http.StatusOK, wantEncoding: "", wantBody: script,
		},
		"brotli accepted but no .br file falls back to gzip": {
			path: "/static/assets/old.js", acceptEncoding: "br, gzip",
			wantStatus: http.StatusOK, wantEncoding: "gzip", wantBody: gz.String(),
		},
		"script without compressed copies is not found": {
			path: "/static/assets/missing.js", acceptEncoding: "br, gzip",
			wantStatus: http.StatusNotFound,
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodGet, tc.path, http.NoBody)
			if tc.acceptEncoding != "" {
				req.Header.Set("Accept-Encoding", tc.acceptEncoding)
			}
			rec := httptest.NewRecorder()
			static.ServeHTTP(rec, req)

			res := rec.Result()
			defer res.Body.Close()

			if res.StatusCode != tc.wantStatus {
				t.Fatalf("status = %d, want %d", res.StatusCode, tc.wantStatus)
			}
			if tc.wantStatus != http.StatusOK {
				return
			}
			if got := res.Header.Get("Content-Encoding"); got != tc.wantEncoding {
				t.Errorf("Content-Encoding = %q, want %q", got, tc.wantEncoding)
			}
			if got := res.Header.Get("Vary"); got != "Accept-Encoding" {
				t.Errorf("Vary = %q, want Accept-Encoding", got)
			}
			if got := res.Header.Get("Content-Type"); got != "application/javascript; charset=utf-8" {
				t.Errorf("Content-Type = %q", got)
			}
			body, err := io.ReadAll(res.Body)
			if err != nil {
				t.Fatal(err)
			}
			if string(body) != tc.wantBody {
				t.Errorf("body = %q, want %q", body, tc.wantBody)
			}
		})
	}
}

func TestAcceptsEncoding(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		header string
		want   bool
	}{
		{"", false},
		{"br", true},
		{"gzip, deflate, br", true},
		{"gzip,br;q=0.8", true},
		{" BR ; q=1.0", true},
		{"br;q=0", false},
		{"br; q=0.0", false},
		{"gzip", false},
		{"brotli", false},
	}
	for _, tc := range testCases {
		if got := acceptsEncoding(tc.header, "br"); got != tc.want {
			t.Errorf("acceptsEncoding(%q, br) = %v, want %v", tc.header, got, tc.want)
		}
	}
}
