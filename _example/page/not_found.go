package page

import (
	"context"
	"net/http"

	"github.com/suger-131997/govite"
)

type NotFoundProps struct {
	Path string `json:"path"`
}

type NotFoundInput struct {
	Path string `path:"path"`
}

func NewNotFoundHandler() *govite.PageHandler[NotFoundInput, NotFoundProps] {
	return govite.NewPageHandler[NotFoundInput, NotFoundProps](govite.PageHandlerConfig[NotFoundInput, NotFoundProps]{
		EntryPoint: "page/not_found.tsx",
		HandleFunc: func(ctx context.Context, in NotFoundInput, res *govite.Response, doc *govite.Document) (NotFoundProps, error) {
			res.SetStatusCode(http.StatusNotFound)
			return NotFoundProps{Path: in.Path}, nil
		},
	})
}
