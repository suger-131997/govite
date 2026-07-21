package page

import (
	"context"
	"log"
	"net/http"

	"github.com/suger-131997/govite"
)

type NotFoundProps struct {
	Path string `json:"path"`
}

func NewNotFoundHandler() *govite.PageHandler[NotFoundProps] {
	return govite.NewPageHandler[NotFoundProps](govite.PageHandlerConfig[NotFoundProps]{
		EntryPoint: "page/not_found.tsx",
		HandleFunc: func(r *http.Request, render func(ctx context.Context, props NotFoundProps) error) {
			ctx := govite.WithStatusCode(r.Context(), http.StatusNotFound)
			if err := render(ctx, NotFoundProps{Path: r.URL.Path}); err != nil {
				log.Printf("render error: %v", err)
			}
		},
	})
}
