package govite

// RenderOption はレンダーコールバックの動作をカスタマイズするオプションです。
type RenderOption func(*renderConfig)

type renderConfig struct {
	title Optional[string]
}

func newRenderConfig(opts []RenderOption) *renderConfig {
	cfg := &renderConfig{}
	for _, opt := range opts {
		opt(cfg)
	}
	return cfg
}

// WithTitle はページの HTML タイトルを設定します。
// 設定しない場合、[Dev] または [Prod] の呼び出し時に指定されたデフォルトタイトルを使用します。
func WithTitle(title string) RenderOption {
	return func(c *renderConfig) {
		c.title = Some(title)
	}
}
