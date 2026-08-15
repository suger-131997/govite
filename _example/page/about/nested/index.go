package nested

import (
	"context"

	"github.com/suger-131997/govite"
)

type IndexProps struct {
	Message string `json:"message"`
}

func NewIndexHandler() *govite.PageHandler[struct{}, IndexProps] {
	return govite.NewPageHandler[struct{}, IndexProps](govite.PageHandlerConfig[struct{}, IndexProps]{
		EntryPoint: "page/about/nested/index.tsx",
		HandleFunc: func(ctx context.Context, in struct{}, res *govite.Response, doc *govite.Document) (IndexProps, error) {
			doc.SetTitle("Go + Vite Demo: Nested Nested About")
			return IndexProps{
				Message: "これは About / Nested のさらに深いページです。",
			}, nil
		},
	})
}
