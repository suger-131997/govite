package app

import (
	"app/page"
	"app/page/about"
	"app/page/about/nested"
	"net/http"
	"path"

	"github.com/suger-131997/govite"
)

func NewRouter(hf *govite.HandlerFactory, fsHandler http.Handler) (*http.ServeMux, error) {
	mux := http.NewServeMux()

	if err := govite.Try(func() {
		mux.HandleFunc("/", func() func(writer http.ResponseWriter, request *http.Request) {
			indexHandler := hf.Handler(page.NewIndexHandler())
			notFoundHandler := hf.Handler(page.NewNotFoundHandler())
			return func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/" || r.URL.Path == "/index.html" {
					indexHandler(w, r)
					return
				}

				if path.Ext(r.URL.Path) != "" {
					fsHandler.ServeHTTP(w, r)
					return
				}

				r.SetPathValue("path", r.URL.Path)
				notFoundHandler(w, r)
			}
		}())

		mux.HandleFunc("/users", hf.Handler(page.NewUsersHandler()))
		mux.HandleFunc("/users/{id}", hf.Handler(page.NewUserHandler()))
		mux.HandleFunc("/about", hf.Handler(page.NewAboutHandler()))
		mux.HandleFunc("/about/nested", hf.Handler(about.NewIndexHandler()))
		mux.HandleFunc("/about/nested/nested", hf.Handler(nested.NewIndexHandler()))
	}); err != nil {
		return nil, err
	}

	return mux, nil
}
