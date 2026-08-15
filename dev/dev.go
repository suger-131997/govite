// Package dev は govite の開発モード向けの [govite.HandlerFactory] を提供します。
// Vite 開発サーバーへのアセットプロキシ、エントリーポイントファイルのオンザフライ生成、
// TypeScript 型定義ファイルの生成、ライブリロードなど、開発時にのみ必要な機能をまとめています。
package dev

import (
	"fmt"
	"html/template"
	"os"

	"github.com/suger-131997/govite"
)

// New は開発モードの [govite.HandlerFactory]、[EntryPointGenerator]、[PropsTypeDefGenerator] を生成します。
// workdir が存在しない場合は作成したうえで、HTML テンプレートをパースしてレンダラーを構成します。
// 既存の workdir は削除されないため、ページの削除や EntryPoint の変更で不要になった
// 生成済みファイルは残り続けます。
// ルートコンポーネントのテンプレート・HTML テンプレート・デフォルトタイトル・デフォルトの lang・
// デフォルトの文字エンコーディング・デフォルトの favicon は、それぞれ
// [WithRootComponentTemplate]・[WithHTMLTemplate]・[WithDefaultTitle]・[WithDefaultLang]・
// [WithDefaultCharset]・[WithDefaultFavicon] で変更しない限りデフォルト値が使われます。
func New(opts ...Option) (*govite.HandlerFactory, *EntryPointGenerator, *PropsTypeDefGenerator, error) {
	cfg := newConfig()
	for _, opt := range opts {
		opt(cfg)
	}

	if err := os.MkdirAll(cfg.workdir(), 0755); err != nil {
		return nil, nil, nil, fmt.Errorf("failed to create workdir: %w", err)
	}

	tmpl, err := template.New("index").Parse(cfg.htmlTemplate)
	if err != nil {
		return nil, nil, nil, err
	}

	entryPointGen, err := newEntryPointGenerator(cfg.workdir(), cfg.rootComponentTmpl)
	if err != nil {
		return nil, nil, nil, err
	}

	propsTypeDefGen := newPropsTypeDefGenerator(cfg.typeDefDir)

	hf := govite.NewHandlerFactory(&rendererFactory{
		entryPointGenerator:   entryPointGen,
		propsTypeDefGenerator: propsTypeDefGen,
		htmlTemplate:          tmpl,
		defaultTitle:          cfg.defaultTitle,
		defaultLang:           cfg.defaultLang,
		defaultCharset:        cfg.defaultCharset,
		defaultFavicon:        cfg.defaultFavicon,
		viteServer:            cfg.viteServer,
		workdir:               cfg.workdir(),
		reloadPath:            cfg.reloadPath,
	})

	return hf, entryPointGen, propsTypeDefGen, nil
}
