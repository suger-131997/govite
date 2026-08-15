package dev

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestOption(t *testing.T) {
	tests := []struct {
		name string
		opts []Option
		want config
	}{
		{
			"defaults",
			nil,
			config{
				workdirBase: "tmp",
				viteServer:  "http://localhost:5173",
				reloadPath:  "/__govite/reload",
			},
		},
		{
			"WithWorkdir",
			[]Option{WithWorkdir("build")},
			config{
				workdirBase: "build",
				viteServer:  "http://localhost:5173",
				reloadPath:  "/__govite/reload",
			},
		},
		{
			"WithWorkdir nested",
			[]Option{WithWorkdir("out/dev")},
			config{
				workdirBase: "out/dev",
				viteServer:  "http://localhost:5173",
				reloadPath:  "/__govite/reload",
			},
		},
		{
			"WithViteServer",
			[]Option{WithViteServer("http://localhost:3000")},
			config{
				workdirBase: "tmp",
				viteServer:  "http://localhost:3000",
				reloadPath:  "/__govite/reload",
			},
		},
		{
			"WithReloadPath",
			[]Option{WithReloadPath("/reload")},
			config{
				workdirBase: "tmp",
				viteServer:  "http://localhost:5173",
				reloadPath:  "/reload",
			},
		},
		{
			"all options",
			[]Option{
				WithWorkdir("build"),
				WithViteServer("http://192.168.1.10:5173"),
				WithReloadPath("/__custom/reload"),
			},
			config{
				workdirBase: "build",
				viteServer:  "http://192.168.1.10:5173",
				reloadPath:  "/__custom/reload",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config{
				workdirBase: "tmp",
				viteServer:  "http://localhost:5173",
				reloadPath:  "/__govite/reload",
			}
			for _, opt := range tt.opts {
				opt(cfg)
			}

			if diff := cmp.Diff(tt.want, *cfg, cmp.AllowUnexported(config{})); diff != "" {
				t.Fatalf("(-want +got)\n%s", diff)
			}
		})
	}
}
