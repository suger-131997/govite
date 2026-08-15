package govite

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestManifestEntryPoint(t *testing.T) {
	m := manifest{
		"src/main.tsx":  {Name: "main", IsEntry: true},
		"src/other.tsx": {Name: "other", IsEntry: false},
	}

	tests := []struct {
		name string
		find string
		want *chunk
	}{
		{"name matches an entry chunk", "main", m["src/main.tsx"]},
		{"name matches a non-entry chunk", "other", nil},
		{"name matches nothing", "missing", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := m.EntryPoint(tt.find)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Fatalf("(-want +got)\n%s", diff)
			}
		})
	}
}

func TestManifestStyleSheets(t *testing.T) {
	// main は shared と other を import し、shared・other はともに common を import する
	// （ダイヤモンド依存）。common.css が2回収集されないことを確認する。
	m := manifest{
		"src/main.tsx":   {CSS: []string{"main.css"}, Imports: []string{"src/shared.tsx", "src/other.tsx"}},
		"src/shared.tsx": {CSS: []string{"shared.css"}, Imports: []string{"src/common.tsx"}},
		"src/other.tsx":  {CSS: []string{"other.css"}, Imports: []string{"src/common.tsx"}},
		"src/common.tsx": {CSS: []string{"common.css"}},
	}

	t.Run("transitive collection with dedup", func(t *testing.T) {
		got := m.StyleSheets("src/main.tsx")
		want := []string{"main.css", "shared.css", "common.css", "other.css"}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Fatalf("(-want +got)\n%s", diff)
		}
	})

	t.Run("chunk not found returns empty", func(t *testing.T) {
		got := m.StyleSheets("does-not-exist")
		if len(got) != 0 {
			t.Fatalf("got %v, want empty", got)
		}
	})
}

func TestManifestModule(t *testing.T) {
	m := manifest{
		"src/main.tsx": {File: "assets/main-abc123.js"},
	}

	tests := []struct {
		name string
		find string
		want string
	}{
		{"chunk exists", "src/main.tsx", "assets/main-abc123.js"},
		{"chunk does not exist", "does-not-exist", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := m.Module(tt.find)
			if got != tt.want {
				t.Errorf("Module() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestManifestPreloadModules(t *testing.T) {
	// main は a と b を import し、a・b はともに common を import する（ダイヤモンド依存）。
	// b は File が空文字列のチャンク（例: CSS のみのチャンク）で、それ自体は結果に含まれないが、
	// その先の import（common）はたどられる。
	m := manifest{
		"src/main.tsx":   {File: "assets/main.js", Imports: []string{"src/a.tsx", "src/b.tsx"}},
		"src/a.tsx":      {File: "assets/a.js", Imports: []string{"src/common.tsx"}},
		"src/b.tsx":      {File: "", Imports: []string{"src/common.tsx"}},
		"src/common.tsx": {File: "assets/common.js"},
	}

	t.Run("transitive collection excludes empty File and dedups", func(t *testing.T) {
		got := m.PreloadModules("src/main.tsx")
		want := []string{"assets/main.js", "assets/a.js", "assets/common.js"}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Fatalf("(-want +got)\n%s", diff)
		}
	})

	t.Run("chunk not found returns empty", func(t *testing.T) {
		got := m.PreloadModules("does-not-exist")
		if len(got) != 0 {
			t.Fatalf("got %v, want empty", got)
		}
	})
}
