package govite

import (
	"context"
)

type RendererCreator interface {
	Create(handler pageHandler) (Renderer, error)
}

// Renderer は指定した props でページをレンダリングし、HTML バイト列を返します。
type Renderer interface {
	Render(ctx context.Context, props any) ([]byte, error)
}

type pageHandler interface {
	EntryPoint() string
}
