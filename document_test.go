package govite

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestDocument(t *testing.T) {
	tests := []struct {
		name string
		do   func(doc *Document)
		want Document
	}{
		{
			"defaults",
			func(doc *Document) {},
			Document{},
		},
		{
			"SetTitle",
			func(doc *Document) {
				doc.SetTitle("Hello")
			},
			Document{title: Some("Hello")},
		},
		{
			"SetTitle empty string",
			func(doc *Document) {
				doc.SetTitle("")
			},
			Document{title: Some("")},
		},
		{
			"last SetTitle wins",
			func(doc *Document) {
				doc.SetTitle("First")
				doc.SetTitle("Second")
			},
			Document{title: Some("Second")},
		},
		{
			"SetLang",
			func(doc *Document) {
				doc.SetLang("en")
			},
			Document{lang: Some("en")},
		},
		{
			"last SetLang wins",
			func(doc *Document) {
				doc.SetLang("en")
				doc.SetLang("ja")
			},
			Document{lang: Some("ja")},
		},
		{
			"SetMeta",
			func(doc *Document) {
				doc.SetMeta("description", "A great app")
			},
			Document{metas: []MetaTag{{Name: "description", Content: "A great app"}}},
		},
		{
			"SetMeta multiple names keeps insertion order",
			func(doc *Document) {
				doc.SetMeta("description", "A great app")
				doc.SetMeta("robots", "noindex")
			},
			Document{metas: []MetaTag{
				{Name: "description", Content: "A great app"},
				{Name: "robots", Content: "noindex"},
			}},
		},
		{
			"SetMeta same name overwrites content in place",
			func(doc *Document) {
				doc.SetMeta("description", "First")
				doc.SetMeta("robots", "noindex")
				doc.SetMeta("description", "Second")
			},
			Document{metas: []MetaTag{
				{Name: "description", Content: "Second"},
				{Name: "robots", Content: "noindex"},
			}},
		},
		{
			"SetCharset",
			func(doc *Document) {
				doc.SetCharset("Shift_JIS")
			},
			Document{charset: Some("Shift_JIS")},
		},
		{
			"last SetCharset wins",
			func(doc *Document) {
				doc.SetCharset("Shift_JIS")
				doc.SetCharset("UTF-8")
			},
			Document{charset: Some("UTF-8")},
		},
		{
			"SetFavicon",
			func(doc *Document) {
				doc.SetFavicon("/custom-favicon.svg")
			},
			Document{favicon: Some("/custom-favicon.svg")},
		},
		{
			"last SetFavicon wins",
			func(doc *Document) {
				doc.SetFavicon("/first.svg")
				doc.SetFavicon("/second.svg")
			},
			Document{favicon: Some("/second.svg")},
		},
		{
			"all setters together",
			func(doc *Document) {
				doc.SetTitle("Hello")
				doc.SetLang("en")
				doc.SetMeta("description", "A great app")
				doc.SetCharset("UTF-8")
				doc.SetFavicon("/favicon.svg")
			},
			Document{
				title:   Some("Hello"),
				lang:    Some("en"),
				charset: Some("UTF-8"),
				favicon: Some("/favicon.svg"),
				metas:   []MetaTag{{Name: "description", Content: "A great app"}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := &Document{}
			tt.do(doc)

			if diff := cmp.Diff(tt.want, *doc, cmp.AllowUnexported(Document{}, Optional[string]{})); diff != "" {
				t.Fatalf("(-want +got)\n%s", diff)
			}
		})
	}
}
