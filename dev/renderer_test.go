package dev

import (
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/suger-131997/govite"
)

func newTestRendererFactory(t *testing.T) *rendererFactory {
	t.Helper()

	workdir := t.TempDir()
	entryPointGen, err := newEntryPointGenerator(workdir, defaultRootComponentTmpl)
	if err != nil {
		t.Fatalf("newEntryPointGenerator() error = %v", err)
	}

	return &rendererFactory{
		entryPointGenerator:   entryPointGen,
		propsTypeDefGenerator: newPropsTypeDefGenerator(t.TempDir()),
		htmlTemplate:          template.Must(template.New("index").Parse(`{{.Title}}`)),
		defaultTitle:          "Default Title",
		defaultLang:           "ja",
		defaultCharset:        "UTF-8",
		defaultFavicon:        "/favicon.svg",
		viteServer:            "http://localhost:5173",
		workdir:               workdir,
		reloadPath:            "/__govite/reload",
	}
}

type rendererTestInput struct {
	ID int `path:"id"`
}

type rendererTestInvalidInput struct {
	ID int `path:"id" query:"id"`
}

type rendererTestProps struct {
	Message string `json:"message"`
}

func TestRendererFactoryCreate(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		rf := newTestRendererFactory(t)
		h := govite.NewPageHandler(govite.PageHandlerConfig[rendererTestInput, rendererTestProps]{EntryPoint: "pages/index.tsx"})

		got, err := rf.Create(h)
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}

		r, ok := got.(*renderer)
		if !ok {
			t.Fatalf("Create() returned %T, want *renderer", got)
		}
		if r.entryPoint != "pages/index.tsx" {
			t.Errorf("entryPoint = %q, want %q", r.entryPoint, "pages/index.tsx")
		}
		if r.defaultTitle != rf.defaultTitle {
			t.Errorf("defaultTitle = %q, want %q", r.defaultTitle, rf.defaultTitle)
		}
		if r.defaultLang != rf.defaultLang {
			t.Errorf("defaultLang = %q, want %q", r.defaultLang, rf.defaultLang)
		}
		if r.defaultCharset != rf.defaultCharset {
			t.Errorf("defaultCharset = %q, want %q", r.defaultCharset, rf.defaultCharset)
		}
		if r.defaultFavicon != rf.defaultFavicon {
			t.Errorf("defaultFavicon = %q, want %q", r.defaultFavicon, rf.defaultFavicon)
		}
		if !strings.Contains(r.reloadScript, rf.reloadPath) {
			t.Errorf("reloadScript = %q, want to contain %q", r.reloadScript, rf.reloadPath)
		}

		if _, err := os.Stat(filepath.Join(rf.workdir, "pages/index.tsx")); err != nil {
			t.Errorf("entry point file was not generated: %v", err)
		}
	})

	t.Run("invalid input tags returns an error without generating the entry point", func(t *testing.T) {
		rf := newTestRendererFactory(t)
		h := govite.NewPageHandler(govite.PageHandlerConfig[rendererTestInvalidInput, rendererTestProps]{EntryPoint: "pages/index.tsx"})

		_, err := rf.Create(h)
		if err == nil {
			t.Fatal("Create() error = nil, want error")
		}
		if _, statErr := os.Stat(filepath.Join(rf.workdir, "pages/index.tsx")); statErr == nil {
			t.Error("entry point file should not be generated when input tags are invalid")
		}
	})

	t.Run("duplicate entry point returns an error", func(t *testing.T) {
		rf := newTestRendererFactory(t)
		h1 := govite.NewPageHandler(govite.PageHandlerConfig[rendererTestInput, rendererTestProps]{EntryPoint: "pages/index.tsx"})
		h2 := govite.NewPageHandler(govite.PageHandlerConfig[rendererTestInput, rendererTestProps]{EntryPoint: "pages/index.tsx"})

		if _, err := rf.Create(h1); err != nil {
			t.Fatalf("first Create() error = %v", err)
		}
		if _, err := rf.Create(h2); err == nil {
			t.Fatal("second Create() error = nil, want error (duplicate entry point)")
		}
	})
}

func TestRendererRender(t *testing.T) {
	tmpl := template.Must(template.New("index").Parse(
		`title={{.Title}} lang={{.Lang}} charset={{.Charset}} favicon={{.Favicon}} ` +
			`metas=[{{range .Metas}}{{.Name}}:{{.Content}};{{end}}] ` +
			`vite={{.ViteServer}} workdir={{.Workdir}} entry={{.EntryPoint}} reload={{.ReloadScript}} ` +
			`<script>window.APP_PROPS={{.AppProps}};</script>`))

	newRenderer := func() *renderer {
		return &renderer{
			entryPoint:     "pages/index.tsx",
			htmlTemplate:   tmpl,
			defaultTitle:   "Default Title",
			defaultLang:    "ja",
			defaultCharset: "UTF-8",
			defaultFavicon: "/favicon.svg",
			viteServer:     "http://localhost:5173",
			workdir:        "tmp/govite",
			reloadScript:   "<script>reload</script>",
		}
	}

	t.Run("uses defaults when Document has nothing set", func(t *testing.T) {
		got, err := newRenderer().Render(rendererTestProps{Message: "hi"}, &govite.Document{})
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}

		for _, want := range []string{
			"title=Default Title",
			"lang=ja",
			"charset=UTF-8",
			"favicon=/favicon.svg",
			"metas=[]",
			"vite=http://localhost:5173",
			"workdir=tmp/govite",
			"entry=pages/index.tsx",
			"reload=<script>reload</script>",
			`window.APP_PROPS={"message":"hi"};`,
		} {
			if !strings.Contains(string(got), want) {
				t.Errorf("Render() = %s, want to contain %q", got, want)
			}
		}
	})

	t.Run("Document overrides defaults and adds meta tags", func(t *testing.T) {
		doc := &govite.Document{}
		doc.SetTitle("Custom Title")
		doc.SetLang("en")
		doc.SetCharset("Shift_JIS")
		doc.SetFavicon("/custom.svg")
		doc.SetMeta("description", "A great app")

		got, err := newRenderer().Render(rendererTestProps{Message: "hi"}, doc)
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}

		for _, want := range []string{
			"title=Custom Title",
			"lang=en",
			"charset=Shift_JIS",
			"favicon=/custom.svg",
			"metas=[description:A great app;]",
		} {
			if !strings.Contains(string(got), want) {
				t.Errorf("Render() = %s, want to contain %q", got, want)
			}
		}
	})

	t.Run("props marshal failure returns an error", func(t *testing.T) {
		_, err := newRenderer().Render(make(chan int), &govite.Document{})
		if err == nil {
			t.Fatal("Render() error = nil, want error")
		}
	})

	t.Run("template execution failure returns an error", func(t *testing.T) {
		r := newRenderer()
		r.htmlTemplate = template.Must(template.New("broken").Parse(`{{.NoSuchField}}`))

		_, err := r.Render(rendererTestProps{Message: "hi"}, &govite.Document{})
		if err == nil {
			t.Fatal("Render() error = nil, want error")
		}
	})
}
