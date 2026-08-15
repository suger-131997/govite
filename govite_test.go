package govite

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

const validManifestJSON = `{
	"src/main.tsx": {
		"file": "assets/main-abc123.js",
		"name": "main",
		"src": "src/main.tsx",
		"isEntry": true,
		"css": ["assets/main-abc123.css"]
	}
}`

func TestNew(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		distFS := fstest.MapFS{
			".vite/manifest.json": {Data: []byte(validManifestJSON)},
		}

		hf, err := New(distFS)
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}

		// 実際に HandlerFactory が機能することを、リクエストを1本通して確認する。
		h := NewPageHandler(PageHandlerConfig[struct{}, struct{}]{
			EntryPoint: "main",
			HandleFunc: func(ctx context.Context, in struct{}, res *Response, doc *Document) (struct{}, error) {
				return struct{}{}, nil
			},
		})
		handlerFunc := hf.Handler(h)

		rec := httptest.NewRecorder()
		handlerFunc(rec, httptest.NewRequest(http.MethodGet, "/", nil))

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if got := rec.Header().Get("Content-Type"); got != "text/html" {
			t.Errorf("Content-Type = %q, want %q", got, "text/html")
		}
		if !strings.Contains(rec.Body.String(), "<title>Title</title>") {
			t.Errorf("body = %s, want to contain the default title", rec.Body.String())
		}
	})

	t.Run("manifest not found", func(t *testing.T) {
		distFS := fstest.MapFS{}

		_, err := New(distFS)
		if err == nil {
			t.Fatal("New() error = nil, want error")
		}
		if !strings.Contains(err.Error(), "failed to open manifest") {
			t.Errorf("New() error = %v, want to contain %q", err, "failed to open manifest")
		}
	})

	t.Run("manifest is invalid JSON", func(t *testing.T) {
		distFS := fstest.MapFS{
			".vite/manifest.json": {Data: []byte("{not valid json")},
		}

		_, err := New(distFS)
		if err == nil {
			t.Fatal("New() error = nil, want error")
		}
		if !strings.Contains(err.Error(), "failed to decode manifest") {
			t.Errorf("New() error = %v, want to contain %q", err, "failed to decode manifest")
		}
	})

	t.Run("HTML template is invalid", func(t *testing.T) {
		distFS := fstest.MapFS{
			".vite/manifest.json": {Data: []byte(validManifestJSON)},
		}

		_, err := New(distFS, WithHTMLTemplate(`{{ .Title `)) // 閉じられていないアクション
		if err == nil {
			t.Fatal("New() error = nil, want error")
		}
	})
}
