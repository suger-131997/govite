package govite

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
)

// New は distFS から Vite のビルドマニフェストを読み込み、[HandlerFactory] を生成します。
// ビルド済みのアセットをそのまま配信するため、本番環境向けの構成です。
// 開発モード向けの機能は [github.com/suger-131997/govite/dev] を使用してください。
// HTML テンプレート・デフォルトタイトル・デフォルトの lang・デフォルトの文字エンコーディング・
// デフォルトの favicon は、それぞれ [WithHTMLTemplate]・[WithDefaultTitle]・[WithDefaultLang]・
// [WithDefaultCharset]・[WithDefaultFavicon] で変更しない限りデフォルト値が使われます。
func New(distFS fs.FS, opts ...Option) (*HandlerFactory, error) {
	cfg := newConfig()
	for _, opt := range opts {
		opt(cfg)
	}

	f, err := distFS.Open(".vite/manifest.json")
	if err != nil {
		return nil, fmt.Errorf("failed to open manifest: %w", err)
	}
	defer f.Close()

	var m manifest
	if err := json.NewDecoder(f).Decode(&m); err != nil {
		return nil, fmt.Errorf("failed to decode manifest: %w", err)
	}

	tmpl, err := template.New("index").Parse(cfg.htmlTemplate)
	if err != nil {
		return nil, err
	}

	return NewHandlerFactory(&rendererFactory{
		htmlTemplate:   tmpl,
		defaultTitle:   cfg.defaultTitle,
		defaultLang:    cfg.defaultLang,
		defaultCharset: cfg.defaultCharset,
		defaultFavicon: cfg.defaultFavicon,
		manifest:       m,
	}), nil
}
