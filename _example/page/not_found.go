package page

import (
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
		HandleFunc: func(r *http.Request, render func(statusCode int, props NotFoundProps, opts ...govite.RenderOption) error) {
			if err := render(http.StatusNotFound, NotFoundProps{Path: r.URL.Path}); err != nil {
				log.Printf("render error: %v", err)
			}
		},
	})
}
