package govite

import (
	"context"
	"errors"
)

type renderCreatorContextKey struct{}

// RenderCreatorFromContext は [Dev.WithRenderCreator] または [WithRenderCreatorForProd] によって
// ctx に格納されたレンダラーファクトリーを取り出します。
// ファクトリーが見つからない場合、または格納された値の型が不正な場合はエラーを返します。
func RenderCreatorFromContext(ctx context.Context) (func(ctx context.Context, handler pageHandler) (Renderer, error), error) {
	value := ctx.Value(renderCreatorContextKey{})
	if value == nil {
		return nil, errors.New("no render creator found in context")
	}
	renderCreator, ok := value.(func(ctx context.Context, handler pageHandler) (Renderer, error))
	if !ok {
		return nil, errors.New("invalid render creator type")
	}

	return renderCreator, nil
}

// Renderer は指定した props でページをレンダリングし、HTML バイト列を返します。
type Renderer interface {
	Render(ctx context.Context, props any) ([]byte, error)
}

type pageHandler interface {
	EntryPoint() string
}
