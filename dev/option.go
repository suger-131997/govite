package dev

import "path/filepath"

// Option は [New] の動作をカスタマイズするオプションです。
type Option func(*config)

type config struct {
	workdirBase string
	viteServer  string
	reloadPath  string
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
