package govite

import "fmt"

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
