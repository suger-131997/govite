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
		HandleFunc: func(r *http.Request, render func(statusCode int, props AboutProps, opts ...govite.RenderOption) error) {
			if err := render(http.StatusOK, AboutProps{
				Message: "これは About ページです。",
			}, govite.WithTitle("Go + Vite Demo: About")); err != nil {
				log.Printf("render error: %v", err)
			}
		},
	})
}
