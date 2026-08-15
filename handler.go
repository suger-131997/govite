package govite

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
)

// PageHandler は入力の型 Input、props の型 Props をパラメーターとするジェネリックな HTTP ページハンドラーです。
// リクエスト処理をユーザーが提供する関数に委譲し、[HandlerFactory.Handler] によって
// 生成されたレンダラーを使って HTML レスポンスを生成します。
type PageHandler[Input any, Props any] struct {
	entryPoint string
	handleFunc func(ctx context.Context, in Input, res *Response, doc *Document) (Props, error)
}

// PageHandlerConfig は [NewPageHandler] の設定を保持します。
type PageHandlerConfig[Input any, Props any] struct {
	// EntryPoint は Vite のエントリーポイントファイルへの相対パスです (例: "pages/index.ts")。
	EntryPoint string
	// HandleFunc はページのアプリケーションロジックです。ctx、Input、[Response]、[Document] を受け取り、
	// props を返します。
	// Input はリクエストから `path`/`query`/`header` タグに従ってデコードされたパスパラメータ・
	// クエリパラメータ・リクエストヘッダーです。使わない場合は struct{} を指定してください。
	// res でステータスコードやリダイレクトなど HTTP レベルの応答を、doc で title などの
	// HTML メタデータを設定できます（どちらも設定しなくても構いません）。
	// 復帰できないエラーが発生した場合は error を返してください。props は無視され、
	// ライブラリが 500 Internal Server Error を返します。
	HandleFunc func(ctx context.Context, in Input, res *Response, doc *Document) (Props, error)
}

// NewPageHandler は指定した設定から新しい [PageHandler] を生成して返します。
func NewPageHandler[Input any, Props any](config PageHandlerConfig[Input, Props]) *PageHandler[Input, Props] {
	return &PageHandler[Input, Props]{
		entryPoint: config.EntryPoint,
		handleFunc: config.HandleFunc,
	}
}

// EntryPoint はこのハンドラーに関連付けられた Vite のエントリーポイントパスを返します。
func (h *PageHandler[Input, Props]) EntryPoint() string {
	return h.entryPoint
}

// PropsType は props の型 Props に対応する [reflect.Type] を返します。
func (h *PageHandler[Input, Props]) PropsType() reflect.Type {
	return reflect.TypeFor[Props]()
}

// InputType は入力の型 Input に対応する [reflect.Type] を返します。
func (h *PageHandler[Input, Props]) InputType() reflect.Type {
	return reflect.TypeFor[Input]()
}

// HandlerFactory は [RendererFactory] を使って [PageHandler] ごとのレンダラーを生成し、
// [net/http.HandlerFunc] を構築します。
// 開発モードでは [github.com/suger-131997/govite/dev.New]、本番モードでは [New] で生成します。
type HandlerFactory struct {
	rendererFactory RendererFactory
	onError         func(err error)
}

// NewHandlerFactory は rendererFactory を使う [HandlerFactory] を生成します。
// [github.com/suger-131997/govite/dev] のように、独自の [RendererFactory] を実装する
// パッケージから利用することを想定しています。
func NewHandlerFactory(rendererFactory RendererFactory) *HandlerFactory {
	return &HandlerFactory{rendererFactory: rendererFactory}
}

// SetOnError はライブラリ内でエラーが発生した際に呼び出されるコールバックを設定します。
// 設定しない場合、エラーは通知されません。
func (hf *HandlerFactory) SetOnError(onError func(err error)) {
	hf.onError = onError
}

// Handler は [PageHandler] に対応するレンダラーを生成し、リクエストを処理する
// [net/http.HandlerFunc] を返します。レンダラーの生成に失敗した場合は panic します。
// （[RendererFactory] の実装によっては、Input のタグの妥当性など他の検証もこの時点で
// 行われることがあります。例えば [github.com/suger-131997/govite/dev] は
// `path`/`query`/`header` タグが同一フィールドに複数指定されていないかを検証します。）
func (hf *HandlerFactory) Handler[Input any, Props any](h *PageHandler[Input, Props]) http.HandlerFunc {
	pageRenderer, err := hf.rendererFactory.Create(h)
	if err != nil {
		panic(fmt.Errorf("failed to create renderer for %s: %w", h.entryPoint, err))
	}

	return func(w http.ResponseWriter, r *http.Request) {
		in, err := decodeRequest[Input](r)
		if err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			if hf.onError != nil {
				hf.onError(err)
			}
			return
		}

		res := newResponse()
		doc := &Document{}

		props, err := h.handleFunc(r.Context(), in, res, doc)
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

		b, err := pageRenderer.Render(props, doc)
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
