package app

import (
	"context"
	"net/http"
	"path"

	"app/page"
	"app/page/about"
	"app/page/about/nested"

	"github.com/suger-131997/govite"
)

func NewRouter(ctx context.Context, hb *govite.HandlerBuilder, fsHandler http.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func() func(writer http.ResponseWriter, request *http.Request) {
		indexHandler := hb.Handle(page.NewIndexHandler())
		notFoundHandler := hb.Handle(page.NewNotFoundHandler())
		return func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" || r.URL.Path == "/index.html" {
				indexHandler(w, r)
				return
			}

			if path.Ext(r.URL.Path) != "" {
				fsHandler.ServeHTTP(w, r)
				return
			}

			notFoundHandler(w, r)
		}
	}())

	mux.HandleFunc("/users", hb.Handle(page.NewUsersHandler()))
	mux.HandleFunc("/users/{id}", hb.Handle(page.NewUserHandler()))
	mux.HandleFunc("/about", hb.Handle(page.NewAboutHandler()))
	mux.HandleFunc("/about/nested", hb.Handle(about.NewIndexHandler()))
	mux.HandleFunc("/about/nested/nested", hb.Handle(nested.NewIndexHandler()))

	return mux
}
