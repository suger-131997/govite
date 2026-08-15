package govite

// Option は [New] の動作をカスタマイズするオプションです。
// WithDefault* 系のオプションは、対応する [Document] のフィールド（[Document.SetTitle] など）が
// 設定されていない場合に使われるデフォルト値を変更します。
type Option func(*config)

type config struct {
	htmlTemplate   string
	defaultTitle   string
	defaultLang    string
	defaultCharset string
	defaultFavicon string
}

// newConfig はデフォルト値を詰めた config を返します。
func newConfig() *config {
	return &config{
		htmlTemplate:   defaultHTMLTemplate,
		defaultTitle:   defaultPageTitle,
		defaultLang:    defaultLang,
		defaultCharset: defaultCharset,
		defaultFavicon: defaultFavicon,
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

const defaultPageTitle = "Title"
const defaultLang = "ja"
const defaultCharset = "UTF-8"
const defaultFavicon = "/favicon.svg"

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
    {{- if .StyleSheets }}
	{{ .StyleSheets }}
	{{- end }}
	{{- if .Modules }}
	{{ .Modules }}
	{{- end }}
	{{- if .PreloadModules }}
	{{ .PreloadModules }}
	{{- end }}
</head>
<body>
    <div id="root"></div>
</body>
</html>
`
