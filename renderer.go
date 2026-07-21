package govite

import (
	"reflect"
)

// RendererFactory は [pageHandler] からモード固有の [Renderer] を生成するインターフェースです。
type RendererFactory interface {
	Create(handler pageHandler) (Renderer, error)
}

// Renderer は指定した props でページをレンダリングし、HTML バイト列を返します。
type Renderer interface {
	Render(props any, cfg *renderConfig) ([]byte, error)
}

// pageHandler は [RendererFactory.Create] に渡されるハンドラーが満たすべきインターフェースです。
type pageHandler interface {
	EntryPoint() string
	PropsType() reflect.Type
}
