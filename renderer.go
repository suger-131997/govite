package govite

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"strings"
)

// rendererFactory は Vite のビルドマニフェストを使って [renderer] を生成する [RendererFactory] の実装です。
// [New] によって構築されます。
type rendererFactory struct {
	htmlTemplate   *template.Template
	defaultTitle   string
	defaultLang    string
	defaultCharset string
	defaultFavicon string
	manifest       manifest
}

func (rf *rendererFactory) Create(handler PageHandlerInfo) (Renderer, error) {
	chunk := rf.manifest.EntryPoint(handler.EntryPoint())
	if chunk == nil {
		return nil, fmt.Errorf("entry point chunk not found: %s", handler.EntryPoint())
	}

	return &renderer{
		htmlTemplate:   rf.htmlTemplate,
		defaultTitle:   rf.defaultTitle,
		defaultLang:    rf.defaultLang,
		defaultCharset: rf.defaultCharset,
		defaultFavicon: rf.defaultFavicon,
		styleSheets:    buildURLTags(`<link rel="stylesheet" href="/`, `">`, rf.manifest.StyleSheets(chunk.Src)...),
		modules:        buildURLTags(`<script type="module" src="/`, `"></script>`, rf.manifest.Module(chunk.Src)),
		preloadModules: buildURLTags(`<link rel="modulepreload" href="/`, `">`, rf.manifest.PreloadModules(chunk.Src)...),
	}, nil
}

// renderer はビルド済みのハッシュ付きアセット URL を埋め込んで HTML をレンダリングする [Renderer] の実装です。
type renderer struct {
	htmlTemplate   *template.Template
	defaultTitle   string
	defaultLang    string
	defaultCharset string
	defaultFavicon string
	styleSheets    template.HTML
	modules        template.HTML
	preloadModules template.HTML
}

type rendererData struct {
	AppProps       template.JS
	Title          string
	Lang           string
	Charset        string
	Favicon        string
	Metas          []MetaTag
	StyleSheets    template.HTML
	Modules        template.HTML
	PreloadModules template.HTML
}

// buildURLTags は urls のそれぞれを tagPrefix と tagSuffix で挟んで連結した HTML 断片を返します。
// 空文字列の URL は無視されます。urls が空の場合は空文字列を返します。
func buildURLTags(tagPrefix, tagSuffix string, urls ...string) template.HTML {
	if len(urls) == 0 {
		return ""
	}

	sb := strings.Builder{}
	for _, url := range urls {
		if url == "" {
			continue
		}
		sb.WriteString(tagPrefix)
		sb.WriteString(url)
		sb.WriteString(tagSuffix)
	}
	return template.HTML(sb.String())
}

func (r *renderer) Render(props any, doc *Document) ([]byte, error) {
	propsJSON, err := json.Marshal(props)
	if err != nil {
		return nil, err
	}

	title := r.defaultTitle
	if v, ok := doc.Title(); ok {
		title = v
	}

	lang := r.defaultLang
	if v, ok := doc.Lang(); ok {
		lang = v
	}

	charset := r.defaultCharset
	if v, ok := doc.Charset(); ok {
		charset = v
	}

	favicon := r.defaultFavicon
	if v, ok := doc.Favicon(); ok {
		favicon = v
	}

	data := rendererData{
		AppProps:       template.JS(propsJSON),
		Title:          title,
		Lang:           lang,
		Charset:        charset,
		Favicon:        favicon,
		Metas:          doc.Metas(),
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
