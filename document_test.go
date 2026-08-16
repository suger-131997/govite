package govite

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestDocument(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		doc := &Document{}

		if title, ok := doc.Title(); ok {
			t.Errorf("Title() = (%q, %v), want ok=false", title, ok)
		}
		if lang, ok := doc.Lang(); ok {
			t.Errorf("Lang() = (%q, %v), want ok=false", lang, ok)
		}
		if charset, ok := doc.Charset(); ok {
			t.Errorf("Charset() = (%q, %v), want ok=false", charset, ok)
		}
		if favicon, ok := doc.Favicon(); ok {
			t.Errorf("Favicon() = (%q, %v), want ok=false", favicon, ok)
		}
		if metas := doc.Metas(); len(metas) != 0 {
			t.Errorf("Metas() = %v, want empty", metas)
		}
	})

	t.Run("Title", func(t *testing.T) {
		doc := &Document{}

		doc.SetTitle("Hello")
		if title, ok := doc.Title(); !ok || title != "Hello" {
			t.Errorf("Title() = (%q, %v), want (%q, true)", title, ok, "Hello")
		}

		doc.SetTitle("")
		if title, ok := doc.Title(); !ok || title != "" {
			t.Errorf("Title() after SetTitle(\"\") = (%q, %v), want (%q, true)", title, ok, "")
		}

		doc.SetTitle("First")
		doc.SetTitle("Second")
		if title, ok := doc.Title(); !ok || title != "Second" {
			t.Errorf("Title() after two SetTitle calls = (%q, %v), want (%q, true) (last call wins)", title, ok, "Second")
		}
	})

	t.Run("Lang", func(t *testing.T) {
		doc := &Document{}

		doc.SetLang("en")
		if lang, ok := doc.Lang(); !ok || lang != "en" {
			t.Errorf("Lang() = (%q, %v), want (%q, true)", lang, ok, "en")
		}

		doc.SetLang("ja")
		if lang, ok := doc.Lang(); !ok || lang != "ja" {
			t.Errorf("Lang() after second SetLang call = (%q, %v), want (%q, true) (last call wins)", lang, ok, "ja")
		}
	})

	t.Run("Charset", func(t *testing.T) {
		doc := &Document{}

		doc.SetCharset("Shift_JIS")
		if charset, ok := doc.Charset(); !ok || charset != "Shift_JIS" {
			t.Errorf("Charset() = (%q, %v), want (%q, true)", charset, ok, "Shift_JIS")
		}

		doc.SetCharset("UTF-8")
		if charset, ok := doc.Charset(); !ok || charset != "UTF-8" {
			t.Errorf("Charset() after second SetCharset call = (%q, %v), want (%q, true) (last call wins)", charset, ok, "UTF-8")
		}
	})

	t.Run("Favicon", func(t *testing.T) {
		doc := &Document{}

		doc.SetFavicon("/custom-favicon.svg")
		if favicon, ok := doc.Favicon(); !ok || favicon != "/custom-favicon.svg" {
			t.Errorf("Favicon() = (%q, %v), want (%q, true)", favicon, ok, "/custom-favicon.svg")
		}

		doc.SetFavicon("/second.svg")
		if favicon, ok := doc.Favicon(); !ok || favicon != "/second.svg" {
			t.Errorf("Favicon() after second SetFavicon call = (%q, %v), want (%q, true) (last call wins)", favicon, ok, "/second.svg")
		}
	})

	t.Run("Meta", func(t *testing.T) {
		doc := &Document{}

		doc.SetMeta("description", "A great app")
		want := []MetaTag{{Name: "description", Content: "A great app"}}
		if diff := cmp.Diff(want, doc.Metas()); diff != "" {
			t.Fatalf("Metas() after SetMeta (-want +got)\n%s", diff)
		}

		doc.SetMeta("robots", "noindex")
		want = []MetaTag{
			{Name: "description", Content: "A great app"},
			{Name: "robots", Content: "noindex"},
		}
		if diff := cmp.Diff(want, doc.Metas()); diff != "" {
			t.Fatalf("Metas() with a second, distinct name (-want +got)\n%s", diff)
		}

		doc.SetMeta("description", "Second")
		want = []MetaTag{
			{Name: "description", Content: "Second"},
			{Name: "robots", Content: "noindex"},
		}
		if diff := cmp.Diff(want, doc.Metas()); diff != "" {
			t.Fatalf("Metas() after overwriting an existing name (-want +got)\n%s", diff)
		}
	})

	t.Run("ResolveMeta", func(t *testing.T) {
		t.Run("returns the defaults when nothing is set", func(t *testing.T) {
			doc := &Document{}

			title, lang, charset, favicon := doc.ResolveMeta("Default Title", "en", "UTF-8", "/favicon.svg")
			if title != "Default Title" || lang != "en" || charset != "UTF-8" || favicon != "/favicon.svg" {
				t.Errorf("ResolveMeta() = (%q, %q, %q, %q), want the defaults unchanged", title, lang, charset, favicon)
			}
		})

		t.Run("uses the set values in place of the defaults", func(t *testing.T) {
			doc := &Document{}
			doc.SetTitle("Custom Title")
			doc.SetLang("ja")
			doc.SetCharset("Shift_JIS")
			doc.SetFavicon("/custom-favicon.svg")

			title, lang, charset, favicon := doc.ResolveMeta("Default Title", "en", "UTF-8", "/favicon.svg")
			if title != "Custom Title" || lang != "ja" || charset != "Shift_JIS" || favicon != "/custom-favicon.svg" {
				t.Errorf("ResolveMeta() = (%q, %q, %q, %q), want the set values", title, lang, charset, favicon)
			}
		})
	})
}
