package page

import (
	"context"

	"github.com/suger-131997/govite"
)

type AboutProps struct {
	Message string `json:"message"`
}

func NewAboutHandler() *govite.PageHandler[struct{}, AboutProps] {
	return govite.NewPageHandler[struct{}, AboutProps](govite.PageHandlerConfig[struct{}, AboutProps]{
		EntryPoint: "page/about.tsx",
		HandleFunc: func(ctx context.Context, in struct{}, res *govite.Response, doc *govite.Document) (AboutProps, error) {
			doc.SetTitle("Go + Vite Demo: About")
			return AboutProps{
				Message: "これは About ページです。",
			}, nil
		},
	})
}
