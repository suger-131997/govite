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
		HandleFunc: func(r *http.Request, res *govite.Response, head *govite.Head, render func(props NotFoundProps) error) {
			res.SetStatusCode(http.StatusNotFound)
			if err := render(NotFoundProps{Path: r.URL.Path}); err != nil {
				log.Printf("render error: %v", err)
			}
		},
	})
}
