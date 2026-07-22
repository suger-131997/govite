package govite

import (
	"path/filepath"
	"testing"
)

func TestDevOption(t *testing.T) {
	tests := []struct {
		name           string
		opts           []DevOption
		wantWorkdir    string
		wantViteServer string
		wantReloadPath string
	}{
		{
			"defaults",
			nil,
			filepath.Join("tmp", "govite"),
			"http://localhost:5173",
			"/__govite/reload",
		},
		{
			"WithWorkdir",
			[]DevOption{WithWorkdir("build")},
			filepath.Join("build", "govite"),
			"http://localhost:5173",
			"/__govite/reload",
		},
		{
			"WithWorkdir nested",
			[]DevOption{WithWorkdir("out/dev")},
			filepath.Join("out/dev", "govite"),
			"http://localhost:5173",
			"/__govite/reload",
		},
		{
			"WithViteServer",
			[]DevOption{WithViteServer("http://localhost:3000")},
			filepath.Join("tmp", "govite"),
			"http://localhost:3000",
			"/__govite/reload",
		},
		{
			"WithReloadPath",
			[]DevOption{WithReloadPath("/reload")},
			filepath.Join("tmp", "govite"),
			"http://localhost:5173",
			"/reload",
		},
		{
			"all options",
			[]DevOption{
				WithWorkdir("build"),
				WithViteServer("http://192.168.1.10:5173"),
				WithReloadPath("/__custom/reload"),
			},
			filepath.Join("build", "govite"),
			"http://192.168.1.10:5173",
			"/__custom/reload",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &devConfig{
				workdirBase: "tmp",
				viteServer:  "http://localhost:5173",
				reloadPath:  "/__govite/reload",
			}
			for _, opt := range tt.opts {
				opt(cfg)
			}

			if got := cfg.workdir(); got != tt.wantWorkdir {
				t.Fatalf("workdir: got %q, want %q", got, tt.wantWorkdir)
			}
			if cfg.viteServer != tt.wantViteServer {
				t.Fatalf("viteServer: got %q, want %q", cfg.viteServer, tt.wantViteServer)
			}
			if cfg.reloadPath != tt.wantReloadPath {
				t.Fatalf("reloadPath: got %q, want %q", cfg.reloadPath, tt.wantReloadPath)
			}
		})
	}
}
