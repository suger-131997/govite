package page

import (
	"context"
	"net/http"

	"github.com/suger-131997/govite"
)

type AboutProps struct {
	Message string `json:"message"`
}

func NewAboutHandler() *govite.PageHandler[AboutProps] {
	return govite.NewPageHandler[AboutProps](govite.PageHandlerConfig[AboutProps]{
		EntryPoint: "page/about.tsx",
		HandleFunc: func(ctx context.Context, r *http.Request, res *govite.Response, head *govite.Head) (AboutProps, error) {
			head.SetTitle("Go + Vite Demo: About")
			return AboutProps{
				Message: "これは About ページです。",
			}, nil
		},
	})
}
