package govite

import (
	"net/http"
	"net/http/httptest"
	"reflect"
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
		// hidden はタグが付いていても非公開（unexported）フィールドはデコード対象から
		// スキップされることを確認するためのフィールド。reflect.Value.SetXxx は
		// unexported フィールドに対して panic するため、field.IsExported() でのガードが
		// 正しく機能していることの確認になる。
		hidden string `path:"id"`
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
		{
			"unexported field is skipped even when its tag matches available data",
			func(r *http.Request) {
				r.SetPathValue("id", "42")
			},
			input{ID: 42},
			false,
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

			if diff := cmp.Diff(tt.want, got, cmp.AllowUnexported(input{})); diff != "" {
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

func TestSetFieldValue(t *testing.T) {
	tests := []struct {
		name    string
		newPtr  func() any
		raw     string
		wantErr bool
		want    any
	}{
		{"uint", func() any { return new(uint) }, "42", false, uint(42)},
		{"uint8", func() any { return new(uint8) }, "255", false, uint8(255)},
		{"uint invalid", func() any { return new(uint) }, "not-a-number", true, nil},
		{"uint negative is rejected", func() any { return new(uint) }, "-1", true, nil},
		{"float32", func() any { return new(float32) }, "3.14", false, float32(3.14)},
		{"float64", func() any { return new(float64) }, "2.71828", false, float64(2.71828)},
		{"float invalid", func() any { return new(float64) }, "not-a-number", true, nil},
		{"bool true", func() any { return new(bool) }, "true", false, true},
		{"bool false", func() any { return new(bool) }, "false", false, false},
		{"bool invalid", func() any { return new(bool) }, "not-a-bool", true, nil},
		{"unsupported kind returns an error", func() any { return new([]string) }, "x", true, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ptr := tt.newPtr()
			fv := reflect.ValueOf(ptr).Elem()

			err := setFieldValue(fv, tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("setFieldValue() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}

			got := fv.Interface()
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Fatalf("(-want +got)\n%s", diff)
			}
		})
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
