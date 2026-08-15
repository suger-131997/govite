package page

import (
	"context"
	"net/http"

	"github.com/suger-131997/govite"
)

type NotFoundProps struct {
	Path string `json:"path"`
}

func NewNotFoundHandler() *govite.PageHandler[NotFoundProps] {
	return govite.NewPageHandler[NotFoundProps](govite.PageHandlerConfig[NotFoundProps]{
		EntryPoint: "page/not_found.tsx",
		HandleFunc: func(ctx context.Context, r *http.Request, res *govite.Response, head *govite.Head) (NotFoundProps, error) {
			res.SetStatusCode(http.StatusNotFound)
			return NotFoundProps{Path: r.URL.Path}, nil
		},
	})
}
