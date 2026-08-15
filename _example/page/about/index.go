package about

import (
	"context"
	"net/http"

	"github.com/suger-131997/govite"
)

type IndexProps struct {
	Message string `json:"message"`
}

func NewIndexHandler() *govite.PageHandler[IndexProps] {
	return govite.NewPageHandler[IndexProps](govite.PageHandlerConfig[IndexProps]{
		EntryPoint: "page/about/index.tsx",
		HandleFunc: func(ctx context.Context, r *http.Request, res *govite.Response, head *govite.Head) (IndexProps, error) {
			head.SetTitle("Go + Vite Demo: Nested About")
			return IndexProps{
				Message: "これは About のネストされたページです。",
			}, nil
		},
	})
}
