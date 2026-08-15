package govite

// Head はレンダリングされる HTML の <head> 内メタデータを設定します。
// title など、HTML ドキュメントの中身に関する設定のみを扱います。
// ステータスコードやリダイレクトなど HTTP レベルの制御は [Response] を使用してください。
type Head struct {
	title Optional[string]
}

// SetTitle はページの HTML タイトルを設定します。
// 設定しない場合、[Dev] または [Prod] の呼び出し時に指定されたデフォルトタイトルを使用します。
func (h *Head) SetTitle(title string) {
	h.title = Some(title)
}
