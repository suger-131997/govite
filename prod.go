package govite

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"strings"
)

// Prod は本番モードの [HandlerFactory] を保持します。
// [NewProd] で生成します。
type Prod struct {
	*HandlerFactory
}

// NewProd は distFS から Vite のビルドマニフェストを読み込み、
// 本番モードの [Prod] を生成します。
func NewProd(
	distFS fs.FS,
	htmlTemplate, defaultTitle string,
) (*Prod, error) {
	f, err := distFS.Open(".vite/manifest.json")
	if err != nil {
		return nil, fmt.Errorf("failed to open manifest: %w", err)
	}
	defer f.Close()

	var m Manifest
	if err := json.NewDecoder(f).Decode(&m); err != nil {
		return nil, fmt.Errorf("failed to decode manifest: %w", err)
	}

	tmpl, err := template.New("index").Parse(htmlTemplate)
	if err != nil {
		return nil, err
	}

	return &Prod{
		HandlerFactory: &HandlerFactory{
			rendererFactory: &prodRendererFactory{
				htmlTemplate: tmpl,
				defaultTitle: defaultTitle,
				manifest:     m,
			},
		},
	}, nil
}

type prodRendererFactory struct {
	htmlTemplate *template.Template
	defaultTitle string
	manifest     Manifest
}

func (rf *prodRendererFactory) Create(handler pageHandler) (Renderer, error) {
	chunk := rf.manifest.EntryPoint(handler.EntryPoint())
	if chunk == nil {
		return nil, fmt.Errorf("entry point chunk not found: %s", handler.EntryPoint())
	}

	return &prodRenderer{
		htmlTemplate:   rf.htmlTemplate,
		defaultTitle:   rf.defaultTitle,
		styleSheets:    buildURLTags(`<link rel="stylesheet" href="/`, `">`, rf.manifest.StyleSheets(chunk.Src)...),
		modules:        buildURLTags(`<script type="module" src="/`, `"></script>`, rf.manifest.Module(chunk.Src)),
		preloadModules: buildURLTags(`<link rel="modulepreload" href="/`, `">`, rf.manifest.PreloadModules(chunk.Src)...),
	}, nil
}

type prodRenderer struct {
	htmlTemplate   *template.Template
	defaultTitle   string
	styleSheets    template.HTML
	modules        template.HTML
	preloadModules template.HTML
}

type prodRendererData struct {
	AppProps       template.JS
	Title          string
	StyleSheets    template.HTML
	Modules        template.HTML
	PreloadModules template.HTML
}

func buildURLTags(tagPrefix, tagSuffix string, urls ...string) template.HTML {
	if len(urls) == 0 || urls[0] == "" {
		return ""
	}

	sb := strings.Builder{}
	for _, url := range urls {
		sb.WriteString(tagPrefix)
		sb.WriteString(url)
		sb.WriteString(tagSuffix)
	}
	return template.HTML(sb.String())
}

func (r *prodRenderer) Render(ctx context.Context, props any) ([]byte, error) {
	propsJSON, err := json.Marshal(props)
	if err != nil {
		return nil, err
	}

	title, ok := TitleFromContext(ctx)
	if !ok {
		title = r.defaultTitle
	}

	data := prodRendererData{
		AppProps:       template.JS(propsJSON),
		Title:          title,
		StyleSheets:    r.styleSheets,
		Modules:        r.modules,
		PreloadModules: r.preloadModules,
	}

	var buf bytes.Buffer
	if err := r.htmlTemplate.Execute(&buf, data); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
