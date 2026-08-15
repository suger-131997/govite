package govite

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestDecodeRequest(t *testing.T) {
	type input struct {
		ID       int    `path:"id"`
		Page     int    `query:"page"`
		Keyword  string `query:"keyword"`
		Auth     string `header:"Authorization"`
		Untagged string
	}

	tests := []struct {
		name      string
		configure func(r *http.Request)
		want      input
		wantErr   bool
	}{
		{
			"all fields set",
			func(r *http.Request) {
				r.SetPathValue("id", "42")
				q := r.URL.Query()
				q.Set("page", "3")
				q.Set("keyword", "golang")
				r.URL.RawQuery = q.Encode()
				r.Header.Set("Authorization", "Bearer token")
			},
			input{ID: 42, Page: 3, Keyword: "golang", Auth: "Bearer token"},
			false,
		},
		{
			"missing values are left as zero value",
			func(r *http.Request) {},
			input{},
			false,
		},
		{
			"invalid int value returns an error",
			func(r *http.Request) {
				r.SetPathValue("id", "not-a-number")
			},
			input{},
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			tt.configure(r)

			got, err := decodeRequest[input](r)
			if (err != nil) != tt.wantErr {
				t.Fatalf("decodeRequest() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}

			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Fatalf("(-want +got)\n%s", diff)
			}
		})
	}
}

func TestDecodeRequestEmptyStruct(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	got, err := decodeRequest[struct{}](r)
	if err != nil {
		t.Fatalf("decodeRequest() error = %v", err)
	}
	if diff := cmp.Diff(struct{}{}, got); diff != "" {
		t.Fatalf("(-want +got)\n%s", diff)
	}
}

func TestDecodeRequestNonStruct(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/?value=42", nil)

	got, err := decodeRequest[int](r)
	if err != nil {
		t.Fatalf("decodeRequest() error = %v", err)
	}
	if got != 0 {
		t.Fatalf("got = %d, want 0 (non-struct Input should never be decoded)", got)
	}
}
