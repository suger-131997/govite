package govite

import (
	"context"
	"log"
	"net/http"
)

// PageHandler は props の型 T をパラメーターとするジェネリックな HTTP ページハンドラーです。
// リクエスト処理をユーザーが提供する関数に委譲し、[HandlerFactory.Create] によって
// 生成されたレンダラーを使って HTML レスポンスを生成します。
type PageHandler[T any] struct {
	entryPoint string
	handleFunc func(r *http.Request, render func(ctx context.Context, props T))
}

// PageHandlerConfig は [NewPageHandler] の設定を保持します。
type PageHandlerConfig[T any] struct {
	// EntryPoint は Vite のエントリーポイントファイルへの相対パスです (例: "pages/index.ts")。
	EntryPoint string
	// HandleFunc はページのアプリケーションロジックです。HTTP リクエストとレンダーコールバックを受け取り、
	// コンテキストと props を渡してレンダーコールバックを呼び出すと HTML 生成とレスポンス書き込みが行われます。
	HandleFunc func(r *http.Request, render func(ctx context.Context, props T))
}

// NewPageHandler は指定した設定から新しい [PageHandler] を生成して返します。
func NewPageHandler[T any](args PageHandlerConfig[T]) *PageHandler[T] {
	return &PageHandler[T]{
		entryPoint: args.EntryPoint,
		handleFunc: args.HandleFunc,
	}
}

// EntryPoint はこのハンドラーに関連付けられた Vite のエントリーポイントパスを返します。
func (h *PageHandler[T]) EntryPoint() string {
	return h.entryPoint
}

// DescribeProps は何も行わないメソッドです。開発モードのレンダラーセットアップ時に
// リフレクションで props の型 T を取得するためだけに存在します。削除しないでください。
func (h *PageHandler[T]) DescribeProps(t T) {}

// HandlerFactory は [RendererFactory] を使って [PageHandler] ごとのレンダラーを生成し、
// [net/http.HandlerFunc] を構築します。
// 開発モードでは [NewDev]、本番モードでは [NewProd] で生成します。
type HandlerFactory struct {
	rendererFactory RendererFactory
}

// Create は [PageHandler] に対応するレンダラーを生成し、リクエストを処理する
// [net/http.HandlerFunc] を返します。レンダラーの生成に失敗した場合はプログラムを終了します。
func (hf *HandlerFactory) Create[T any](h *PageHandler[T]) http.HandlerFunc {
	renderer, err := hf.rendererFactory.Create(h)
	if err != nil {
		log.Fatalf(
			"failed to create renderer at %s: %v",
			h.entryPoint,
			err,
		)
	}

	return func(w http.ResponseWriter, r *http.Request) {
		h.handleFunc(r, func(ctx context.Context, props T) {
			res, err := renderer.Render(ctx, props)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "text/html")

			if stateCode, ok := StatusCodeFromContext(ctx); ok {
				w.WriteHeader(stateCode)
			}

			if _, err := w.Write(res); err != nil {
				log.Printf("failed to write response: %v", err)
				return
			}
		})
	}
}
