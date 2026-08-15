package govite

import (
	"html/template"
	"strings"
	"testing"
)

func TestRendererFactoryCreate(t *testing.T) {
	m := manifest{
		"src/main.tsx": {
			Name:    "main",
			Src:     "src/main.tsx",
			File:    "assets/main-abc123.js",
			IsEntry: true,
			CSS:     []string{"assets/main-abc123.css"},
			Imports: []string{"src/vendor.tsx"},
		},
		"src/vendor.tsx": {
			Src:  "src/vendor.tsx",
			File: "assets/vendor-def456.js",
			CSS:  []string{"assets/vendor-def456.css"},
		},
	}

	rf := &rendererFactory{
		htmlTemplate:   template.Must(template.New("index").Parse(`{{.Title}}`)),
		defaultTitle:   "Default Title",
		defaultLang:    "ja",
		defaultCharset: "UTF-8",
		defaultFavicon: "/favicon.svg",
		manifest:       m,
	}

	t.Run("entry point found", func(t *testing.T) {
		h := NewPageHandler(PageHandlerConfig[struct{}, struct{}]{EntryPoint: "main"})

		got, err := rf.Create(h)
		if err != nil {
			t.Fatalf("Create() error = %v", err)
		}

		r, ok := got.(*renderer)
		if !ok {
			t.Fatalf("Create() returned %T, want *renderer", got)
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

		wantStyleSheets := template.HTML(`<link rel="stylesheet" href="/assets/main-abc123.css"><link rel="stylesheet" href="/assets/vendor-def456.css">`)
		if r.styleSheets != wantStyleSheets {
			t.Errorf("styleSheets = %s, want %s", r.styleSheets, wantStyleSheets)
		}

		wantModules := template.HTML(`<script type="module" src="/assets/main-abc123.js"></script>`)
		if r.modules != wantModules {
			t.Errorf("modules = %s, want %s", r.modules, wantModules)
		}

		wantPreloadModules := template.HTML(`<link rel="modulepreload" href="/assets/main-abc123.js"><link rel="modulepreload" href="/assets/vendor-def456.js">`)
		if r.preloadModules != wantPreloadModules {
			t.Errorf("preloadModules = %s, want %s", r.preloadModules, wantPreloadModules)
		}
	})

	t.Run("entry point not found", func(t *testing.T) {
		h := NewPageHandler(PageHandlerConfig[struct{}, struct{}]{EntryPoint: "does-not-exist"})

		_, err := rf.Create(h)
		if err == nil {
			t.Fatal("Create() error = nil, want error")
		}
		if !strings.Contains(err.Error(), "does-not-exist") {
			t.Errorf("Create() error = %v, want to contain %q", err, "does-not-exist")
		}
	})
}

func TestRendererRender(t *testing.T) {
	tmpl := template.Must(template.New("index").Parse(
		`title={{.Title}} lang={{.Lang}} charset={{.Charset}} favicon={{.Favicon}} ` +
			`metas=[{{range .Metas}}{{.Name}}:{{.Content}};{{end}}] ` +
			`styles={{.StyleSheets}} modules={{.Modules}} preload={{.PreloadModules}} ` +
			`<script>window.APP_PROPS={{.AppProps}};</script>`))

	newRenderer := func() *renderer {
		return &renderer{
			htmlTemplate:   tmpl,
			defaultTitle:   "Default Title",
			defaultLang:    "ja",
			defaultCharset: "UTF-8",
			defaultFavicon: "/favicon.svg",
			styleSheets:    `<link rel="stylesheet" href="/main.css">`,
			modules:        `<script type="module" src="/main.js"></script>`,
			preloadModules: `<link rel="modulepreload" href="/main.js">`,
		}
	}

	type testRenderProps struct {
		Message string `json:"message"`
	}

	t.Run("uses defaults when Document has nothing set", func(t *testing.T) {
		got, err := newRenderer().Render(testRenderProps{Message: "hi"}, &Document{})
		if err != nil {
			t.Fatalf("Render() error = %v", err)
		}

		for _, want := range []string{
			"title=Default Title",
			"lang=ja",
			"charset=UTF-8",
			"favicon=/favicon.svg",
			"metas=[]",
			`window.APP_PROPS={"message":"hi"};`,
			`<link rel="stylesheet" href="/main.css">`,
			`<script type="module" src="/main.js"></script>`,
			`<link rel="modulepreload" href="/main.js">`,
		} {
			if !strings.Contains(string(got), want) {
				t.Errorf("Render() = %s, want to contain %q", got, want)
			}
		}
	})

	t.Run("Document overrides defaults and adds meta tags", func(t *testing.T) {
		doc := &Document{}
		doc.SetTitle("Custom Title")
		doc.SetLang("en")
		doc.SetCharset("Shift_JIS")
		doc.SetFavicon("/custom.svg")
		doc.SetMeta("description", "A great app")

		got, err := newRenderer().Render(testRenderProps{Message: "hi"}, doc)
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
		_, err := newRenderer().Render(make(chan int), &Document{})
		if err == nil {
			t.Fatal("Render() error = nil, want error")
		}
	})

	t.Run("template execution failure returns an error", func(t *testing.T) {
		r := newRenderer()
		r.htmlTemplate = template.Must(template.New("broken").Parse(`{{.NoSuchField}}`))

		_, err := r.Render(testRenderProps{Message: "hi"}, &Document{})
		if err == nil {
			t.Fatal("Render() error = nil, want error")
		}
	})
}

func TestBuildURLTags(t *testing.T) {
	tests := []struct {
		name   string
		prefix string
		suffix string
		urls   []string
		want   template.HTML
	}{
		{"no urls", `<link href="`, `">`, nil, ""},
		{"single url", `<link href="`, `">`, []string{"a.css"}, `<link href="a.css">`},
		{"multiple urls", `<link href="`, `">`, []string{"a.css", "b.css"}, `<link href="a.css"><link href="b.css">`},
		{"empty strings are skipped", `<link href="`, `">`, []string{"", "a.css", ""}, `<link href="a.css">`},
		{"all empty strings result in empty output", `<link href="`, `">`, []string{"", ""}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildURLTags(tt.prefix, tt.suffix, tt.urls...)
			if got != tt.want {
				t.Errorf("buildURLTags() = %s, want %s", got, tt.want)
			}
		})
	}
}
