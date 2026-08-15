package govite

// Option は [New] の動作をカスタマイズするオプションです。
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

// WithDefaultTitle はページタイトルが設定されていない場合に使われるデフォルトのタイトルを変更します。
func WithDefaultTitle(title string) Option {
	return func(c *config) {
		c.defaultTitle = title
	}
}

// WithDefaultLang はページの lang（<html lang="..."> の値）が設定されていない場合に使われる
// デフォルトの lang を変更します。
func WithDefaultLang(lang string) Option {
	return func(c *config) {
		c.defaultLang = lang
	}
}

// WithDefaultCharset はページの文字エンコーディングが設定されていない場合に使われる
// デフォルトの文字エンコーディングを変更します。
func WithDefaultCharset(charset string) Option {
	return func(c *config) {
		c.defaultCharset = charset
	}
}

// WithDefaultFavicon はページの favicon が設定されていない場合に使われるデフォルトの favicon の URL を変更します。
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
