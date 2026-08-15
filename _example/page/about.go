package page

import (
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
		HandleFunc: func(r *http.Request, res *govite.Response, head *govite.Head, render func(props AboutProps) error) {
			head.SetTitle("Go + Vite Demo: About")
			if err := render(AboutProps{
				Message: "これは About ページです。",
			}); err != nil {
				log.Printf("render error: %v", err)
			}
		},
	})
}
