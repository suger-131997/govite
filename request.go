package govite

import (
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"sync"
)

// decodeRequest は r のパスパラメータ・クエリパラメータ・リクエストヘッダーから
// Input を組み立てて返します。Input のフィールドは `path`/`query`/`header` タグでそれぞれの
// 取得元と対応するキーを指定してください（1フィールドにつきいずれか1つ）。
// タグの付いていないフィールドはゼロ値のままになります。
// 対応する値が存在しないフィールドもゼロ値のままになりますが、値が存在するのに
// フィールドの型に変換できない場合はエラーを返します。
func decodeRequest[Input any](r *http.Request) (Input, error) {
	var in Input

	v := reflect.ValueOf(&in).Elem()
	if v.Kind() != reflect.Struct {
		return in, nil
	}

	// query タグを持つフィールドが存在する場合にのみ、初回アクセス時に一度だけパースする。
	query := sync.OnceValue(r.URL.Query)

	for field := range v.Type().Fields() {
		if !field.IsExported() {
			continue
		}

		raw, ok := lookupTaggedValue(r, query, field)
		if !ok {
			continue
		}

		if err := setFieldValue(v.FieldByIndex(field.Index), raw); err != nil {
			return in, fmt.Errorf("govite: failed to decode field %q: %w", field.Name, err)
		}
	}

	return in, nil
}

// lookupTaggedValue は field に付いた `path`/`query`/`header` タグに従って r・query から値を取得します。
// query は呼び出し側で渡す遅延評価用の関数で、`query` タグを持つフィールドに対してのみ呼び出されます。
// 値が存在しない場合は ok が false になります。
func lookupTaggedValue(r *http.Request, query func() url.Values, field reflect.StructField) (string, bool) {
	if name, ok := field.Tag.Lookup("path"); ok {
		value := r.PathValue(name)
		return value, value != ""
	}
	if name, ok := field.Tag.Lookup("query"); ok {
		q := query()
		if !q.Has(name) {
			return "", false
		}
		return q.Get(name), true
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
