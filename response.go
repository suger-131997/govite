package govite

import "net/http"

// Response はこのリクエストに対する HTTP レベルの応答制御を行います。
// ステータスコードやリダイレクトなど、転送に関する設定のみを扱います。
// HTML ドキュメントのメタデータ（title など）は [Document] を使用してください。
type Response struct {
	statusCode int
	redirect   Optional[redirectTarget]
}

type redirectTarget struct {
	url string
}

func newResponse() *Response {
	return &Response{statusCode: http.StatusOK}
}

// SetStatusCode はレスポンスの HTTP ステータスコードを設定します。
// 設定しない場合のデフォルトは http.StatusOK です。
func (res *Response) SetStatusCode(code int) {
	res.statusCode = code
}

// Redirect は url へのリダイレクトを設定します。
// 呼び出すと HTML のレンダリングはスキップされ、Location ヘッダーとステータスコード code のみが返されます。
func (res *Response) Redirect(url string, code int) {
	res.redirect = Some(redirectTarget{url: url})
	res.statusCode = code
}
