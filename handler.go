package govite

import (
	"fmt"
	"net/http"
	"reflect"
)

// PageHandler は props の型 T をパラメーターとするジェネリックな HTTP ページハンドラーです。
// リクエスト処理をユーザーが提供する関数に委譲し、[HandlerFactory.Handler] によって
// 生成されたレンダラーを使って HTML レスポンスを生成します。
type PageHandler[T any] struct {
	entryPoint string
	handleFunc func(r *http.Request, res *Response, head *Head, render func(props T) error)
}

// PageHandlerConfig は [NewPageHandler] の設定を保持します。
type PageHandlerConfig[T any] struct {
	// EntryPoint は Vite のエントリーポイントファイルへの相対パスです (例: "pages/index.ts")。
	EntryPoint string
	// HandleFunc はページのアプリケーションロジックです。HTTP リクエスト、[Response]、[Head]、
	// レンダーコールバックを受け取ります。
	// res でステータスコードやリダイレクトなど HTTP レベルの応答を、head で title などの
	// HTML メタデータを設定できます（どちらも設定しなくても構いません）。
	// props を渡してレンダーコールバックを呼び出すと HTML 生成とレスポンス書き込みが行われます。
	// レンダーコールバックはレンダリングに失敗した場合にエラーを返します。
	// エラー時のレスポンスはライブラリが書き込むため、呼び出し側ではログ記録等に利用してください。
	HandleFunc func(r *http.Request, res *Response, head *Head, render func(props T) error)
}

// NewPageHandler は指定した設定から新しい [PageHandler] を生成して返します。
func NewPageHandler[T any](config PageHandlerConfig[T]) *PageHandler[T] {
	return &PageHandler[T]{
		entryPoint: config.EntryPoint,
		handleFunc: config.HandleFunc,
	}
}

// EntryPoint はこのハンドラーに関連付けられた Vite のエントリーポイントパスを返します。
func (h *PageHandler[T]) EntryPoint() string {
	return h.entryPoint
}

// PropsType は props の型 T に対応する [reflect.Type] を返します。
func (h *PageHandler[T]) PropsType() reflect.Type {
	return reflect.TypeFor[T]()
}

// HandlerFactory は [RendererFactory] を使って [PageHandler] ごとのレンダラーを生成し、
// [net/http.HandlerFunc] を構築します。
// 開発モードでは [Dev]、本番モードでは [Prod] で生成します。
type HandlerFactory struct {
	rendererFactory RendererFactory
	onError         func(err error)
}

// SetOnError はライブラリ内でエラーが発生した際に呼び出されるコールバックを設定します。
// 設定しない場合、エラーは通知されません。
func (hf *HandlerFactory) SetOnError(onError func(err error)) {
	hf.onError = onError
}

// Handler は [PageHandler] に対応するレンダラーを生成し、リクエストを処理する
// [net/http.HandlerFunc] を返します。レンダラーの生成に失敗した場合は panic します。
func (hf *HandlerFactory) Handler[T any](h *PageHandler[T]) http.HandlerFunc {
	renderer, err := hf.rendererFactory.Create(h)
	if err != nil {
		panic(fmt.Errorf("failed to create renderer for %s: %w", h.entryPoint, err))
	}

	return func(w http.ResponseWriter, r *http.Request) {
		res := newResponse()
		head := &Head{}

		h.handleFunc(r, res, head, func(props T) error {
			if redirect, ok := res.redirect.Get(); ok {
				w.Header().Set("Location", redirect.url)
				w.WriteHeader(res.statusCode)
				return nil
			}

			b, err := renderer.Render(props, head)
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				if hf.onError != nil {
					hf.onError(err)
				}
				return err
			}

			w.Header().Set("Content-Type", "text/html")
			w.WriteHeader(res.statusCode)

			if _, err := w.Write(b); err != nil {
				if hf.onError != nil {
					hf.onError(err)
				}
				return err
			}
			return nil
		})
	}
}
