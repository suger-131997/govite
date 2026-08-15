package dev

import "path/filepath"

// Option は [New] の動作をカスタマイズするオプションです。
// WithDefault* 系のオプションは、対応する [govite.Document] のフィールド（[govite.Document.SetTitle] など）が
// 設定されていない場合に使われるデフォルト値を変更します。
type Option func(*config)

type config struct {
	workdirBase       string
	viteServer        string
	reloadPath        string
	rootComponentTmpl string
	htmlTemplate      string
	defaultTitle      string
	defaultLang       string
	defaultCharset    string
	defaultFavicon    string
	typeDefDir        string
}

// newConfig はデフォルト値を詰めた config を返します。
func newConfig() *config {
	return &config{
		workdirBase:       "tmp",
		viteServer:        "http://localhost:5173",
		reloadPath:        "/__govite/reload",
		rootComponentTmpl: defaultRootComponentTmpl,
		htmlTemplate:      defaultHTMLTemplate,
		defaultTitle:      defaultPageTitle,
		defaultLang:       defaultLang,
		defaultCharset:    defaultCharset,
		defaultFavicon:    defaultFavicon,
		typeDefDir:        ".",
	}
}

func (c *config) workdir() string {
	return filepath.Join(c.workdirBase, "govite")
}

// WithWorkdir はエントリーポイントファイルの出力先ディレクトリを変更します。
// デフォルトは "tmp" です。
func WithWorkdir(dir string) Option {
	return func(c *config) {
		c.workdirBase = dir
	}
}

// WithViteServer は Vite 開発サーバーの URL を変更します。
// デフォルトは "http://localhost:5173" です。
func WithViteServer(url string) Option {
	return func(c *config) {
		c.viteServer = url
	}
}

// WithReloadPath はライブリロード用 SSE エンドポイントのパスを変更します。
// デフォルトは "/__govite/reload" です。
// [ReloadHandler] をマウントするパスと一致させてください。
func WithReloadPath(path string) Option {
	return func(c *config) {
		c.reloadPath = path
	}
}

// WithRootComponentTemplate はエントリーポイントのルートコンポーネントを生成する際の
// テンプレートを変更します。デフォルトは React 用のテンプレートです。
func WithRootComponentTemplate(tmpl string) Option {
	return func(c *config) {
		c.rootComponentTmpl = tmpl
	}
}

// WithHTMLTemplate はページをレンダリングする際の HTML テンプレートを変更します。
func WithHTMLTemplate(tmpl string) Option {
	return func(c *config) {
		c.htmlTemplate = tmpl
	}
}

// WithDefaultTitle はデフォルトのページタイトルを変更します（デフォルトは "Title"）。
func WithDefaultTitle(title string) Option {
	return func(c *config) {
		c.defaultTitle = title
	}
}

// WithDefaultLang はデフォルトの lang（<html lang="..."> の値）を変更します（デフォルトは "ja"）。
func WithDefaultLang(lang string) Option {
	return func(c *config) {
		c.defaultLang = lang
	}
}

// WithDefaultCharset はデフォルトの文字エンコーディングを変更します（デフォルトは "UTF-8"）。
func WithDefaultCharset(charset string) Option {
	return func(c *config) {
		c.defaultCharset = charset
	}
}

// WithDefaultFavicon はデフォルトの favicon の URL を変更します（デフォルトは "/favicon.svg"）。
func WithDefaultFavicon(favicon string) Option {
	return func(c *config) {
		c.defaultFavicon = favicon
	}
}

// WithTypeDefDir は [PropsTypeDefGenerator.Generate] が TypeScript の型定義ファイルを
// 書き出すディレクトリを変更します。デフォルトはカレントディレクトリです。
func WithTypeDefDir(dir string) Option {
	return func(c *config) {
		c.typeDefDir = dir
	}
}

const defaultPageTitle = "Title"
const defaultLang = "ja"
const defaultCharset = "UTF-8"
const defaultFavicon = "/favicon.svg"

const defaultRootComponentTmpl = `
import { StrictMode } from "react";
import { createRoot } from 'react-dom/client'
import App from '~/{{ .EntryPoint }}'
import '~/global.css'


createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App {...(window.APP_PROPS || {})}/>
  </StrictMode>
)
`

const defaultHTMLTemplate = `
<!DOCTYPE html>
<html lang="{{ .Lang }}">
<head>
    <meta charset="{{ .Charset }}">
    <link rel="icon" type="image/svg+xml" href="{{ .Favicon }}" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{ .Title }}</title>
    {{- range .Metas }}
    <meta name="{{ .Name }}" content="{{ .Content }}">
    {{- end }}
	<script>window.APP_PROPS={{ .AppProps }};</script>
    <script type="module">
        import RefreshRuntime from '{{ .ViteServer }}/@react-refresh'
        RefreshRuntime.injectIntoGlobalHook(window)
        window.$RefreshReg$ = () => {}
        window.$RefreshSig$ = () => (type) => type
        window.__vite_plugin_react_preamble_installed__ = true
    </script>
    <script type="module" src="{{ .ViteServer }}/@vite/client"></script>
    <script type="module" src="{{ .ViteServer }}/{{ .Workdir }}/{{ .EntryPoint }}"></script>
</head>
<body>
    <div id="root"></div>
    {{ .ReloadScript }}
</body>
</html>
`
