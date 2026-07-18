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

// Prod は本番モードの設定を保持し、Vite ビルド成果物からレンダラーを提供します。
type Prod struct {
	manifest Manifest
}

// NewProd は distFS から Vite のビルドマニフェストを読み込み、本番モードの設定を生成します。
func NewProd(distFS fs.FS) (*Prod, error) {
	f, err := distFS.Open(".vite/manifest.json")
	if err != nil {
		return nil, fmt.Errorf("failed to open manifest: %w", err)
	}
	defer f.Close()

	var m Manifest
	if err := json.NewDecoder(f).Decode(&m); err != nil {
		return nil, fmt.Errorf("failed to decode manifest: %w", err)
	}

	return &Prod{manifest: m}, nil
}

// WithRenderCreator は本番モードのレンダラーファクトリーを ctx に付与します。
// htmlTemplate はページの骨格となる Go HTML テンプレート、defaultTitle はデフォルトのページタイトルです。
func (p *Prod) WithRenderCreator(ctx context.Context, htmlTemplate, defaultTitle string) (context.Context, error) {
	tmpl, err := template.New("index").Parse(htmlTemplate)
	if err != nil {
		return nil, err
	}

	return context.WithValue(ctx, renderCreatorContextKey{}, newProdRendererCreator(tmpl, defaultTitle, p.manifest)), nil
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

func newProdRendererCreator(htmlTemplate *template.Template, defaultTitle string, m Manifest) func(ctx context.Context, handler pageHandler) (Renderer, error) {
	return func(ctx context.Context, handler pageHandler) (Renderer, error) {
		chunk := m.EntryPoint(handler.EntryPoint())
		if chunk == nil {
			return nil, fmt.Errorf("entry point chunk not found: %s", handler.EntryPoint())
		}

		return &prodRenderer{
			htmlTemplate:   htmlTemplate,
			defaultTitle:   defaultTitle,
			styleSheets:    buildURLTags(`<link rel="stylesheet" href="/`, `">`, m.StyleSheets(chunk.Src)...),
			modules:        buildURLTags(`<script type="module" src="/`, `"></script>`, m.Module(chunk.Src)),
			preloadModules: buildURLTags(`<link rel="modulepreload" href="/`, `">`, m.PreloadModules(chunk.Src)...),
		}, nil
	}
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
