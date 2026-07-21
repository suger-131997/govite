package nested

import (
	"context"
	"log"
	"net/http"

	"github.com/suger-131997/govite"
)

type IndexProps struct {
	Message string `json:"message"`
}

func NewIndexHandler() *govite.PageHandler[IndexProps] {
	return govite.NewPageHandler[IndexProps](govite.PageHandlerConfig[IndexProps]{
		EntryPoint: "page/about/nested/index.tsx",
		HandleFunc: func(r *http.Request, render func(ctx context.Context, props IndexProps) error) {
			ctx := r.Context()
			ctx = govite.WithTitle(ctx, "Go + Vite Demo: Nested Nested About")

			if err := render(ctx, IndexProps{
				Message: "これは About / Nested のさらに深いページです。",
			}); err != nil {
				log.Printf("render error: %v", err)
			}
		},
	})
}
