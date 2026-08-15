package govite

// Head はレンダリングされる HTML の <head> 内メタデータを設定します。
// title など、HTML ドキュメントの中身に関する設定のみを扱います。
// ステータスコードやリダイレクトなど HTTP レベルの制御は [Response] を使用してください。
type Head struct {
	title Optional[string]
}

// SetTitle はページの HTML タイトルを設定します。
// 設定しない場合、[github.com/suger-131997/govite/dev.New] または [New] の呼び出し時に
// 指定されたデフォルトタイトルを使用します。
func (h *Head) SetTitle(title string) {
	h.title = Some(title)
}

// Title は [Head.SetTitle] で設定された値を返します。設定されていない場合、ok は false になります。
// [Renderer] の実装（[github.com/suger-131997/govite/dev] など）がデフォルトタイトルとの
// 出し分けを行うために使用します。
func (h *Head) Title() (string, bool) {
	return h.title.Get()
}
