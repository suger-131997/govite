package govite

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
)

// PageHandler は props の型 T をパラメーターとするジェネリックな HTTP ページハンドラーです。
// リクエスト処理をユーザーが提供する関数に委譲し、[HandlerFactory.Handler] によって
// 生成されたレンダラーを使って HTML レスポンスを生成します。
type PageHandler[T any] struct {
	entryPoint string
	handleFunc func(ctx context.Context, r *http.Request, res *Response, head *Head) (T, error)
}

// PageHandlerConfig は [NewPageHandler] の設定を保持します。
type PageHandlerConfig[T any] struct {
	// EntryPoint は Vite のエントリーポイントファイルへの相対パスです (例: "pages/index.ts")。
	EntryPoint string
	// HandleFunc はページのアプリケーションロジックです。ctx、HTTP リクエスト、[Response]、[Head] を受け取り、
	// props を返します。
	// res でステータスコードやリダイレクトなど HTTP レベルの応答を、head で title などの
	// HTML メタデータを設定できます（どちらも設定しなくても構いません）。
	// 復帰できないエラーが発生した場合は error を返してください。props は無視され、
	// ライブラリが 500 Internal Server Error を返します。
	HandleFunc func(ctx context.Context, r *http.Request, res *Response, head *Head) (T, error)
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

		props, err := h.handleFunc(r.Context(), r, res, head)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			if hf.onError != nil {
				hf.onError(err)
			}
			return
		}

		if redirect, ok := res.redirect.Get(); ok {
			w.Header().Set("Location", redirect.url)
			w.WriteHeader(res.statusCode)
			return
		}

		b, err := renderer.Render(props, head)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			if hf.onError != nil {
				hf.onError(err)
			}
			return
		}

		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(res.statusCode)

		if _, err := w.Write(b); err != nil {
			if hf.onError != nil {
				hf.onError(err)
			}
		}
	}
}
