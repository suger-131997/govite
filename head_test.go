package govite

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestHead(t *testing.T) {
	tests := []struct {
		name string
		do   func(head *Head)
		want Head
	}{
		{
			"defaults",
			func(head *Head) {},
			Head{},
		},
		{
			"SetTitle",
			func(head *Head) {
				head.SetTitle("Hello")
			},
			Head{title: Some("Hello")},
		},
		{
			"SetTitle empty string",
			func(head *Head) {
				head.SetTitle("")
			},
			Head{title: Some("")},
		},
		{
			"last SetTitle wins",
			func(head *Head) {
				head.SetTitle("First")
				head.SetTitle("Second")
			},
			Head{title: Some("Second")},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			head := &Head{}
			tt.do(head)

			if diff := cmp.Diff(tt.want, *head, cmp.AllowUnexported(Head{}, Optional[string]{})); diff != "" {
				t.Fatalf("(-want +got)\n%s", diff)
			}
		})
	}
}
