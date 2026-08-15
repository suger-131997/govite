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
// workdir の初期化（削除と再作成）を行い、HTML テンプレートをパースしてレンダラーを構成します。
func New(
	rootComponentTmpl string,
	htmlTemplate, defaultTitle string,
	opts ...Option,
) (*govite.HandlerFactory, *EntryPointGenerator, *PropsTypeDefGenerator, error) {
	cfg := &config{
		workdirBase: "tmp",
		viteServer:  "http://localhost:5173",
		reloadPath:  "/__govite/reload",
	}
	for _, opt := range opts {
		opt(cfg)
	}

	if err := os.MkdirAll(cfg.workdir(), 0755); err != nil {
		return nil, nil, nil, fmt.Errorf("failed to create workdir: %w", err)
	}

	tmpl, err := template.New("index").Parse(htmlTemplate)
	if err != nil {
		return nil, nil, nil, err
	}

	entryPointGen, err := newEntryPointGenerator(cfg.workdir(), rootComponentTmpl)
	if err != nil {
		return nil, nil, nil, err
	}

	propsTypeDefGen := newPropsTypeDefGenerator()

	hf := govite.NewHandlerFactory(&rendererFactory{
		entryPointGenerator:   entryPointGen,
		propsTypeDefGenerator: propsTypeDefGen,
		htmlTemplate:          tmpl,
		defaultTitle:          defaultTitle,
		viteServer:            cfg.viteServer,
		workdir:               cfg.workdir(),
		reloadPath:            cfg.reloadPath,
	})

	return hf, entryPointGen, propsTypeDefGen, nil
}
