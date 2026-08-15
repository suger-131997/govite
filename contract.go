package govite

import (
	"reflect"
)

// RendererFactory は [PageHandlerInfo] からモード固有の [Renderer] を生成するインターフェースです。
// govite 本体の外（[dev] パッケージなど）で実装できるよう公開されています。
type RendererFactory interface {
	Create(handler PageHandlerInfo) (Renderer, error)
}

// Renderer は指定した props と [Document] でページをレンダリングし、HTML バイト列を返します。
// props は JSON シリアライズ可能な任意の値で、テンプレートに埋め込まれます。
// doc には title などの HTML メタデータが格納されます。
// govite 本体の外（[dev] パッケージなど）で実装できるよう公開されています。
type Renderer interface {
	Render(props any, doc *Document) ([]byte, error)
}

// PageHandlerInfo は [RendererFactory.Create] に渡されるハンドラーが満たすべきインターフェースです。
// [PageHandler] はこのインターフェースを満たします。
type PageHandlerInfo interface {
	EntryPoint() string
	PropsType() reflect.Type
	InputType() reflect.Type
}
