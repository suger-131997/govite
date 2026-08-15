package govite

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
			*newConfig(),
		},
		{
			"WithHTMLTemplate",
			[]Option{WithHTMLTemplate("<html></html>")},
			withConfig(func(c *config) { c.htmlTemplate = "<html></html>" }),
		},
		{
			"WithDefaultTitle",
			[]Option{WithDefaultTitle("My App")},
			withConfig(func(c *config) { c.defaultTitle = "My App" }),
		},
		{
			"WithDefaultLang",
			[]Option{WithDefaultLang("en")},
			withConfig(func(c *config) { c.defaultLang = "en" }),
		},
		{
			"WithDefaultCharset",
			[]Option{WithDefaultCharset("Shift_JIS")},
			withConfig(func(c *config) { c.defaultCharset = "Shift_JIS" }),
		},
		{
			"WithDefaultFavicon",
			[]Option{WithDefaultFavicon("/custom-favicon.svg")},
			withConfig(func(c *config) { c.defaultFavicon = "/custom-favicon.svg" }),
		},
		{
			"all options",
			[]Option{
				WithHTMLTemplate("<html></html>"),
				WithDefaultTitle("My App"),
				WithDefaultLang("en"),
				WithDefaultCharset("Shift_JIS"),
				WithDefaultFavicon("/custom-favicon.svg"),
			},
			withConfig(func(c *config) {
				c.htmlTemplate = "<html></html>"
				c.defaultTitle = "My App"
				c.defaultLang = "en"
				c.defaultCharset = "Shift_JIS"
				c.defaultFavicon = "/custom-favicon.svg"
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := newConfig()
			for _, opt := range tt.opts {
				opt(cfg)
			}

			if diff := cmp.Diff(tt.want, *cfg, cmp.AllowUnexported(config{})); diff != "" {
				t.Fatalf("(-want +got)\n%s", diff)
			}
		})
	}
}

// withConfig はデフォルト値を詰めた config に mutate を適用した値を返します。
func withConfig(mutate func(*config)) config {
	c := newConfig()
	mutate(c)
	return *c
}
