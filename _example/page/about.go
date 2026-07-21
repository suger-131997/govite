package page

import (
	"context"
	"log"
	"net/http"

	"github.com/suger-131997/govite"
)

type AboutProps struct {
	Message string `json:"message"`
}

func NewAboutHandler() *govite.PageHandler[AboutProps] {
	return govite.NewPageHandler[AboutProps](govite.PageHandlerConfig[AboutProps]{
		EntryPoint: "page/about.tsx",
		HandleFunc: func(r *http.Request, render func(ctx context.Context, props AboutProps) error) {
			ctx := r.Context()
			ctx = govite.WithTitle(ctx, "Go + Vite Demo: About")

			if err := render(ctx, AboutProps{
				Message: "これは About ページです。",
			}); err != nil {
				log.Printf("render error: %v", err)
			}
		},
	})
}
