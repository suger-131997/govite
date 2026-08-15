package govite

// Document はレンダリングされる HTML ドキュメントのメタデータを設定します。
// title や lang など、<html> タグ・<head> タグの中身に関する設定のみを扱います。
// ステータスコードやリダイレクトなど HTTP レベルの制御は [Response] を使用してください。
type Document struct {
	title   Optional[string]
	lang    Optional[string]
	charset Optional[string]
	favicon Optional[string]
	metas   []MetaTag
}

// MetaTag は [Document.SetMeta] で追加される <meta name="..." content="..."> タグ 1 つ分を表します。
type MetaTag struct {
	Name    string
	Content string
}

// SetTitle はページの HTML タイトルを設定します。
// 設定しない場合、[github.com/suger-131997/govite/dev.New] または [New] の呼び出し時に
// 指定されたデフォルトタイトルを使用します。
func (d *Document) SetTitle(title string) {
	d.title = Some(title)
}

// Title は [Document.SetTitle] で設定された値を返します。設定されていない場合、ok は false になります。
// [Renderer] の実装（[github.com/suger-131997/govite/dev] など）がデフォルトタイトルとの
// 出し分けを行うために使用します。
func (d *Document) Title() (string, bool) {
	return d.title.Get()
}

// SetLang は <html lang="..."> の値を設定します。
// 設定しない場合、[github.com/suger-131997/govite/dev.New] または [New] の呼び出し時に
// 指定されたデフォルトの lang を使用します。
func (d *Document) SetLang(lang string) {
	d.lang = Some(lang)
}

// Lang は [Document.SetLang] で設定された値を返します。設定されていない場合、ok は false になります。
// [Renderer] の実装がデフォルトの lang との出し分けを行うために使用します。
func (d *Document) Lang() (string, bool) {
	return d.lang.Get()
}

// SetMeta は <meta name="{name}" content="{content}"> タグを追加します。
// meta description（name="description"）をはじめ、robots や theme-color など
// 専用メソッドを用意していない任意の meta タグを設定するために使用します。
// 同じ name で複数回呼び出した場合、最後に設定した content で上書きされます（出力順は初回登場時の位置のまま）。
func (d *Document) SetMeta(name, content string) {
	for i, m := range d.metas {
		if m.Name == name {
			d.metas[i].Content = content
			return
		}
	}
	d.metas = append(d.metas, MetaTag{Name: name, Content: content})
}

// Metas は [Document.SetMeta] で追加された meta タグを設定順に返します。
// [Renderer] の実装が任意の meta タグを出力するために使用します。
func (d *Document) Metas() []MetaTag {
	return append([]MetaTag(nil), d.metas...)
}

// SetCharset はページの文字エンコーディング（meta charset）を設定します。
// 設定しない場合、[github.com/suger-131997/govite/dev.New] または [New] の呼び出し時に
// 指定されたデフォルトの文字エンコーディングを使用します。
func (d *Document) SetCharset(charset string) {
	d.charset = Some(charset)
}

// Charset は [Document.SetCharset] で設定された値を返します。設定されていない場合、ok は false になります。
// [Renderer] の実装がデフォルトの文字エンコーディングとの出し分けを行うために使用します。
func (d *Document) Charset() (string, bool) {
	return d.charset.Get()
}

// SetFavicon はページの favicon の URL を設定します。
// 設定しない場合、[github.com/suger-131997/govite/dev.New] または [New] の呼び出し時に
// 指定されたデフォルトの favicon を使用します。
func (d *Document) SetFavicon(favicon string) {
	d.favicon = Some(favicon)
}

// Favicon は [Document.SetFavicon] で設定された値を返します。設定されていない場合、ok は false になります。
// [Renderer] の実装がデフォルトの favicon との出し分けを行うために使用します。
func (d *Document) Favicon() (string, bool) {
	return d.favicon.Get()
}
