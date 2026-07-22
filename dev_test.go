package govite

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestDevOption(t *testing.T) {
	tests := []struct {
		name string
		opts []DevOption
		want devConfig
	}{
		{
			"defaults",
			nil,
			devConfig{
				workdirBase: "tmp",
				viteServer:  "http://localhost:5173",
				reloadPath:  "/__govite/reload",
			},
		},
		{
			"WithWorkdir",
			[]DevOption{WithWorkdir("build")},
			devConfig{
				workdirBase: "build",
				viteServer:  "http://localhost:5173",
				reloadPath:  "/__govite/reload",
			},
		},
		{
			"WithWorkdir nested",
			[]DevOption{WithWorkdir("out/dev")},
			devConfig{
				workdirBase: "out/dev",
				viteServer:  "http://localhost:5173",
				reloadPath:  "/__govite/reload",
			},
		},
		{
			"WithViteServer",
			[]DevOption{WithViteServer("http://localhost:3000")},
			devConfig{
				workdirBase: "tmp",
				viteServer:  "http://localhost:3000",
				reloadPath:  "/__govite/reload",
			},
		},
		{
			"WithReloadPath",
			[]DevOption{WithReloadPath("/reload")},
			devConfig{
				workdirBase: "tmp",
				viteServer:  "http://localhost:5173",
				reloadPath:  "/reload",
			},
		},
		{
			"all options",
			[]DevOption{
				WithWorkdir("build"),
				WithViteServer("http://192.168.1.10:5173"),
				WithReloadPath("/__custom/reload"),
			},
			devConfig{
				workdirBase: "build",
				viteServer:  "http://192.168.1.10:5173",
				reloadPath:  "/__custom/reload",
			},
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

			if diff := cmp.Diff(tt.want, *cfg, cmp.AllowUnexported(devConfig{})); diff != "" {
				t.Fatalf("(-want +got)\n%s", diff)
			}
		})
	}
}
