package govite

// RenderOption はレンダーコールバックの動作をカスタマイズするオプションです。
type RenderOption func(*callConfig)

type callConfig struct {
	render   renderConfig
	response responseConfig
}

type renderConfig struct {
	title Optional[string]
}

type responseConfig struct {
	redirect Optional[string]
}

func newCallConfig(opts []RenderOption) *callConfig {
	cfg := &callConfig{}
	for _, opt := range opts {
		opt(cfg)
	}
	return cfg
}

// WithTitle はページの HTML タイトルを設定します。
// 設定しない場合、[Dev] または [Prod] の呼び出し時に指定されたデフォルトタイトルを使用します。
func WithTitle(title string) RenderOption {
	return func(c *callConfig) {
		c.render.title = Some(title)
	}
}

// WithRedirect はリダイレクト先の URL を設定します。
// このオプションを指定すると HTML レンダリングはスキップされ、
// Location ヘッダーのみが設定されます。
func WithRedirect(url string) RenderOption {
	return func(c *callConfig) {
		c.response.redirect = Some(url)
	}
}
