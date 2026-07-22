package govite

import "fmt"

// Optional は値が設定されているかどうかを表現するジェネリックな型です。
type Optional[T any] struct {
	value T
	valid bool
}

// Some は値が設定された [Optional] を返します。
func Some[T any](v T) Optional[T] {
	return Optional[T]{value: v, valid: true}
}

// Get は値と設定済みかどうかを返します。
func (o Optional[T]) Get() (T, bool) {
	return o.value, o.valid
}

// Try は f を実行し、f 内で panic が発生した場合は recover して error として返します。
// [HandlerFactory.Handler] が panic する場面でエラーハンドリングを行いたい場合に使用します。
func Try(f func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(error); ok {
				err = e
			} else {
				err = fmt.Errorf("%v", r)
			}
		}
	}()

	f()

	return
}
