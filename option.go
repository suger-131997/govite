package govite

// Option は [New] の動作をカスタマイズするオプションです。
type Option func(*config)

type config struct {
	htmlTemplate string
	defaultTitle string
}

// newConfig はデフォルト値を詰めた config を返します。
func newConfig() *config {
	return &config{
		htmlTemplate: defaultHTMLTemplate,
		defaultTitle: defaultPageTitle,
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

const defaultPageTitle = "Title"

const defaultHTMLTemplate = `
<!DOCTYPE html>
<html lang="ja">
<head>
    <meta charset="UTF-8">
    <link rel="icon" type="image/svg+xml" href="/favicon.svg" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{ .Title }}</title>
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
