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
		HandleFunc: func(r *http.Request, render func(statusCode int, props IndexProps, opts ...govite.RenderOption) error) {
			if err := render(http.StatusOK, IndexProps{
				Message: "これは About / Nested のさらに深いページです。",
			}, govite.WithTitle("Go + Vite Demo: Nested Nested About")); err != nil {
				log.Printf("render error: %v", err)
			}
		},
	})
}
