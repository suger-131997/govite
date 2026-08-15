package dev

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/suger-131997/govite"
)

type devTestProps struct {
	Message string `json:"message"`
}

// TestNew は New が返す *govite.HandlerFactory が実際に機能することを、
// httptest でリクエストを1本通して確認します。
// 生成された HTML に window.APP_PROPS・タイトル・Vite dev サーバーのスクリプトタグ・
// reload スクリプトが含まれることを検証します。
func TestNew(t *testing.T) {
	hf, entryPointGen, propsTypeDefGen, err := New(WithWorkdir(t.TempDir()))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if entryPointGen == nil {
		t.Fatal("New() returned a nil EntryPointGenerator")
	}
	if propsTypeDefGen == nil {
		t.Fatal("New() returned a nil PropsTypeDefGenerator")
	}

	h := govite.NewPageHandler(govite.PageHandlerConfig[struct{}, devTestProps]{
		EntryPoint: "pages/index.tsx",
		HandleFunc: func(ctx context.Context, in struct{}, res *govite.Response, doc *govite.Document) (devTestProps, error) {
			doc.SetTitle("Hello")
			return devTestProps{Message: "hi"}, nil
		},
	})
	handlerFunc := hf.Handler(h)

	rec := httptest.NewRecorder()
	handlerFunc(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "text/html" {
		t.Errorf("Content-Type = %q, want %q", got, "text/html")
	}

	body := rec.Body.String()
	for _, want := range []string{
		`window.APP_PROPS={"message":"hi"};`,
		"<title>Hello</title>",
		`src="http://localhost:5173/@vite/client"`,
		`pages/index.tsx"></script>`,
		`new EventSource("/__govite/reload")`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body does not contain %q\nbody = %s", want, body)
		}
	}
}

func TestNewInvalidWorkdir(t *testing.T) {
	// t.TempDir() の下に通常ファイルを作り、その配下をワークディレクトリに指定することで
	// os.MkdirAll を失敗させる。
	blocker := t.TempDir() + "/blocker"
	if err := os.WriteFile(blocker, nil, 0644); err != nil {
		t.Fatalf("failed to create blocker file: %v", err)
	}

	_, _, _, err := New(WithWorkdir(blocker))
	if err == nil {
		t.Fatal("New() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "failed to create workdir") {
		t.Errorf("New() error = %v, want to contain %q", err, "failed to create workdir")
	}
}

func TestNewInvalidHTMLTemplate(t *testing.T) {
	_, _, _, err := New(WithWorkdir(t.TempDir()), WithHTMLTemplate(`{{ .Title `))
	if err == nil {
		t.Fatal("New() error = nil, want error")
	}
}

func TestNewInvalidRootComponentTemplate(t *testing.T) {
	_, _, _, err := New(WithWorkdir(t.TempDir()), WithRootComponentTemplate(`{{ .Broken `))
	if err == nil {
		t.Fatal("New() error = nil, want error")
	}
}
