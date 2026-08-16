package govite

// Document はレンダリングされる HTML ドキュメントのメタデータを設定します。
// title や lang など、<html> タグ・<head> タグの中身に関する設定のみを扱います。
// ステータスコードやリダイレクトなど HTTP レベルの制御は [Response] を使用してください。
//
// Title・Lang・Charset・Favicon はそれぞれ対応する Set メソッドで設定しない限り未設定のままで、
// [Renderer] の実装は [github.com/suger-131997/govite/dev.New] または [New] の呼び出し時に
// 指定されたデフォルト値を使用します。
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
func (d *Document) SetTitle(title string) {
	d.title = Some(title)
}

// Title は [Document.SetTitle] で設定された値を返します。未設定の場合 ok は false になります。
func (d *Document) Title() (string, bool) {
	return d.title.Get()
}

// SetLang は <html lang="..."> の値を設定します。
func (d *Document) SetLang(lang string) {
	d.lang = Some(lang)
}

// Lang は [Document.SetLang] で設定された値を返します。未設定の場合 ok は false になります。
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
func (d *Document) Metas() []MetaTag {
	return append([]MetaTag(nil), d.metas...)
}

// SetCharset はページの文字エンコーディング（meta charset）を設定します。
func (d *Document) SetCharset(charset string) {
	d.charset = Some(charset)
}

// Charset は [Document.SetCharset] で設定された値を返します。未設定の場合 ok は false になります。
func (d *Document) Charset() (string, bool) {
	return d.charset.Get()
}

// SetFavicon はページの favicon の URL を設定します。
func (d *Document) SetFavicon(favicon string) {
	d.favicon = Some(favicon)
}

// Favicon は [Document.SetFavicon] で設定された値を返します。未設定の場合 ok は false になります。
func (d *Document) Favicon() (string, bool) {
	return d.favicon.Get()
}

// ResolveMeta は title・lang・charset・favicon を返します。それぞれ対応する Set メソッドで
// 設定されていない場合は、渡された defaultTitle・defaultLang・defaultCharset・defaultFavicon が
// 代わりに使われます。[Renderer] の実装がデフォルト値との出し分けを行うために使用します。
func (d *Document) ResolveMeta(defaultTitle, defaultLang, defaultCharset, defaultFavicon string) (title, lang, charset, favicon string) {
	title = defaultTitle
	if v, ok := d.title.Get(); ok {
		title = v
	}

	lang = defaultLang
	if v, ok := d.lang.Get(); ok {
		lang = v
	}

	charset = defaultCharset
	if v, ok := d.charset.Get(); ok {
		charset = v
	}

	favicon = defaultFavicon
	if v, ok := d.favicon.Get(); ok {
		favicon = v
	}

	return title, lang, charset, favicon
}
