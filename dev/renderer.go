package dev

import (
	"bytes"
	"encoding/json"
	"html/template"

	"github.com/suger-131997/govite"
)

// rendererFactory は開発モード向けの [renderer] を生成する [govite.RendererFactory] の実装です。
// [New] によって構築されます。
type rendererFactory struct {
	entryPointGenerator   *EntryPointGenerator
	propsTypeDefGenerator *PropsTypeDefGenerator

	htmlTemplate   *template.Template
	defaultTitle   string
	defaultLang    string
	defaultCharset string
	defaultFavicon string

	viteServer string
	workdir    string
	reloadPath string
}

func (rf *rendererFactory) Create(handler govite.PageHandlerInfo) (govite.Renderer, error) {
	if err := validateInputTags(handler.InputType()); err != nil {
		return nil, err
	}

	err := rf.entryPointGenerator.Generate(handler.EntryPoint())
	if err != nil {
		return nil, err
	}

	rf.propsTypeDefGenerator.RegisterPropsType(handler.PropsType())

	return &renderer{
		entryPoint:     handler.EntryPoint(),
		htmlTemplate:   rf.htmlTemplate,
		defaultTitle:   rf.defaultTitle,
		defaultLang:    rf.defaultLang,
		defaultCharset: rf.defaultCharset,
		defaultFavicon: rf.defaultFavicon,
		viteServer:     rf.viteServer,
		workdir:        rf.workdir,
		reloadScript:   buildReloadScript(rf.reloadPath),
	}, nil
}

// renderer は Vite 開発サーバーへのアセット参照を埋め込んで HTML をレンダリングする
// [govite.Renderer] の実装です。
type renderer struct {
	entryPoint     string
	htmlTemplate   *template.Template
	defaultTitle   string
	defaultLang    string
	defaultCharset string
	defaultFavicon string

	viteServer   string
	workdir      string
	reloadScript string
}

type rendererData struct {
	AppProps     template.JS
	Title        string
	Lang         string
	Charset      string
	Favicon      string
	Metas        []govite.MetaTag
	ViteServer   string
	Workdir      string
	EntryPoint   string
	ReloadScript template.HTML
}

func (r *renderer) Render(props any, doc *govite.Document) ([]byte, error) {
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
		AppProps:     template.JS(propsJSON),
		Title:        title,
		Lang:         lang,
		Charset:      charset,
		Favicon:      favicon,
		Metas:        doc.Metas(),
		ViteServer:   r.viteServer,
		Workdir:      r.workdir,
		EntryPoint:   r.entryPoint,
		ReloadScript: template.HTML(r.reloadScript),
	}

	var buf bytes.Buffer
	if err := r.htmlTemplate.Execute(&buf, data); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
