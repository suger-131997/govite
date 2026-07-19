package app

import (
	"net/http"
	"path"

	"app/page"
	"app/page/about"
	"app/page/about/nested"

	"github.com/suger-131997/govite"
)

func NewRouter(f *govite.HandlerFactory, fsHandler http.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func() func(writer http.ResponseWriter, request *http.Request) {
		indexHandler := f.Create(page.NewIndexHandler())
		notFoundHandler := f.Create(page.NewNotFoundHandler())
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

	mux.HandleFunc("/users", f.Create(page.NewUsersHandler()))
	mux.HandleFunc("/users/{id}", f.Create(page.NewUserHandler()))
	mux.HandleFunc("/about", f.Create(page.NewAboutHandler()))
	mux.HandleFunc("/about/nested", f.Create(about.NewIndexHandler()))
	mux.HandleFunc("/about/nested/nested", f.Create(nested.NewIndexHandler()))

	return mux
}
