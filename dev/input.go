package dev

import (
	"fmt"
	"reflect"
)

// validateInputTags は t の各フィールドが `path`/`query`/`header` タグのうちいずれか1つだけを
// 持つことを検証します。同一フィールドに複数指定されている場合はエラーを返します。
// タグの付いていないフィールドはエラーになりません（値を取得しないだけです）。
//
// この検証は開発モードでのみ行われます。本番モードでは行われません。
func validateInputTags(t reflect.Type) error {
	if t.Kind() != reflect.Struct {
		return nil
	}

	for field := range t.Fields() {
		if !field.IsExported() {
			continue
		}

		n := 0
		for _, key := range [...]string{"path", "query", "header"} {
			if _, ok := field.Tag.Lookup(key); ok {
				n++
			}
		}
		if n > 1 {
			return fmt.Errorf("govite/dev: field %q has more than one of path/query/header tags", field.Name)
		}
	}

	return nil
}
