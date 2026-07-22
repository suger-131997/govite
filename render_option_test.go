package govite

import "testing"

func TestRenderOption(t *testing.T) {
	tests := []struct {
		name            string
		opts            []RenderOption
		wantTitle       string
		wantHasTitle    bool
		wantRedirect    string
		wantHasRedirect bool
	}{
		{
			"defaults",
			nil,
			"", false,
			"", false,
		},
		{
			"WithTitle",
			[]RenderOption{WithTitle("Hello")},
			"Hello", true,
			"", false,
		},
		{
			"WithTitle empty string",
			[]RenderOption{WithTitle("")},
			"", true,
			"", false,
		},
		{
			"WithRedirect",
			[]RenderOption{WithRedirect("/users")},
			"", false,
			"/users", true,
		},
		{
			"WithTitle and WithRedirect",
			[]RenderOption{WithTitle("Page"), WithRedirect("/home")},
			"Page", true,
			"/home", true,
		},
		{
			"last WithTitle wins",
			[]RenderOption{WithTitle("First"), WithTitle("Second")},
			"Second", true,
			"", false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := newCallConfig(tt.opts)

			title, hasTitle := cfg.render.title.Get()
			if hasTitle != tt.wantHasTitle {
				t.Fatalf("title valid: got %v, want %v", hasTitle, tt.wantHasTitle)
			}
			if title != tt.wantTitle {
				t.Fatalf("title value: got %q, want %q", title, tt.wantTitle)
			}

			redirect, hasRedirect := cfg.response.redirect.Get()
			if hasRedirect != tt.wantHasRedirect {
				t.Fatalf("redirect valid: got %v, want %v", hasRedirect, tt.wantHasRedirect)
			}
			if redirect != tt.wantRedirect {
				t.Fatalf("redirect value: got %q, want %q", redirect, tt.wantRedirect)
			}
		})
	}
}
