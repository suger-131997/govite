package govite

import (
	"fmt"
	"net/http"
	"reflect"
	"strconv"
)

// validateInputTags は t の各フィールドが `path`/`query`/`header` タグのうちいずれか1つだけを
// 持つことを検証します。同一フィールドに複数指定されている場合はエラーを返します。
// タグの付いていないフィールドはエラーになりません（値を取得しないだけです）。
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
			return fmt.Errorf("govite: field %q has more than one of path/query/header tags", field.Name)
		}
	}

	return nil
}

// decodeRequest は r のパスパラメータ・クエリパラメータ・リクエストヘッダーから
// Input を組み立てて返します。Input のフィールドは `path`/`query`/`header` タグでそれぞれの
// 取得元と対応するキーを指定してください（1フィールドにつきいずれか1つ。複数指定は
// [validateInputTags] で構築時にエラーとして検出されます）。
// タグの付いていないフィールドはゼロ値のままになります。
// 対応する値が存在しないフィールドもゼロ値のままになりますが、値が存在するのに
// フィールドの型に変換できない場合はエラーを返します。
func decodeRequest[Input any](r *http.Request) (Input, error) {
	var in Input

	v := reflect.ValueOf(&in).Elem()
	if v.Kind() != reflect.Struct {
		return in, nil
	}

	for field := range v.Type().Fields() {
		if !field.IsExported() {
			continue
		}

		raw, ok := lookupTaggedValue(r, field)
		if !ok {
			continue
		}

		if err := setFieldValue(v.FieldByIndex(field.Index), raw); err != nil {
			return in, fmt.Errorf("govite: failed to decode field %q: %w", field.Name, err)
		}
	}

	return in, nil
}

// lookupTaggedValue は field に付いた `path`/`query`/`header` タグに従って r から値を取得します。
// 値が存在しない場合は ok が false になります。
func lookupTaggedValue(r *http.Request, field reflect.StructField) (string, bool) {
	if name, ok := field.Tag.Lookup("path"); ok {
		value := r.PathValue(name)
		return value, value != ""
	}
	if name, ok := field.Tag.Lookup("query"); ok {
		if !r.URL.Query().Has(name) {
			return "", false
		}
		return r.URL.Query().Get(name), true
	}
	if name, ok := field.Tag.Lookup("header"); ok {
		value := r.Header.Get(name)
		return value, value != ""
	}
	return "", false
}

// setFieldValue は raw を fv の型に変換して設定します。
func setFieldValue(fv reflect.Value, raw string) error {
	switch fv.Kind() {
	case reflect.String:
		fv.SetString(raw)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return err
		}
		fv.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return err
		}
		fv.SetUint(n)
	case reflect.Float32, reflect.Float64:
		n, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return err
		}
		fv.SetFloat(n)
	case reflect.Bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return err
		}
		fv.SetBool(b)
	default:
		return fmt.Errorf("unsupported field type: %s", fv.Kind())
	}
	return nil
}
