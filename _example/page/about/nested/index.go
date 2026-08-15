package nested

import (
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
		HandleFunc: func(r *http.Request, res *govite.Response, head *govite.Head, render func(props IndexProps) error) {
			head.SetTitle("Go + Vite Demo: Nested Nested About")
			if err := render(IndexProps{
				Message: "これは About / Nested のさらに深いページです。",
			}); err != nil {
				log.Printf("render error: %v", err)
			}
		},
	})
}
