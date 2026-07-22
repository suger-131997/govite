package govite

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestRenderOption(t *testing.T) {
	tests := []struct {
		name string
		opts []RenderOption
		want callConfig
	}{
		{
			"defaults",
			nil,
			callConfig{},
		},
		{
			"WithTitle",
			[]RenderOption{WithTitle("Hello")},
			callConfig{render: renderConfig{title: Some("Hello")}},
		},
		{
			"WithTitle empty string",
			[]RenderOption{WithTitle("")},
			callConfig{render: renderConfig{title: Some("")}},
		},
		{
			"WithRedirect",
			[]RenderOption{WithRedirect("/users")},
			callConfig{response: responseConfig{redirect: Some("/users")}},
		},
		{
			"WithTitle and WithRedirect",
			[]RenderOption{WithTitle("Page"), WithRedirect("/home")},
			callConfig{
				render:   renderConfig{title: Some("Page")},
				response: responseConfig{redirect: Some("/home")},
			},
		},
		{
			"last WithTitle wins",
			[]RenderOption{WithTitle("First"), WithTitle("Second")},
			callConfig{render: renderConfig{title: Some("Second")}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := newCallConfig(tt.opts)
			if diff := cmp.Diff(tt.want, *got, cmp.AllowUnexported(callConfig{}, renderConfig{}, responseConfig{}, Optional[string]{})); diff != "" {
				t.Fatalf("(-want +got)\n%s", diff)
			}
		})
	}
}
