package dev

import (
	"reflect"
	"testing"
)

func TestValidateInputTags(t *testing.T) {
	type onlyPath struct {
		ID string `path:"id"`
	}
	type untagged struct {
		Name string
	}
	type mixed struct {
		ID   string `path:"id"`
		Name string
	}
	type pathAndQuery struct {
		ID string `path:"id" query:"id"`
	}
	type allThree struct {
		ID string `path:"id" query:"id" header:"id"`
	}

	tests := []struct {
		name    string
		t       reflect.Type
		wantErr bool
	}{
		{"single tag", reflect.TypeFor[onlyPath](), false},
		{"no tag", reflect.TypeFor[untagged](), false},
		{"mixed tagged and untagged fields", reflect.TypeFor[mixed](), false},
		{"non-struct", reflect.TypeFor[int](), false},
		{"empty struct", reflect.TypeFor[struct{}](), false},
		{"path and query on the same field", reflect.TypeFor[pathAndQuery](), true},
		{"path, query and header on the same field", reflect.TypeFor[allThree](), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateInputTags(tt.t)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateInputTags() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
