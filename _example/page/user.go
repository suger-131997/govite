package page

import (
	"log"
	"net/http"
	"strconv"

	"github.com/suger-131997/govite"
)

type UserDetailProps struct {
	User  User `json:"user"`
	Found bool `json:"found"`
}

func NewUserHandler() *govite.PageHandler[UserDetailProps] {
	return govite.NewPageHandler[UserDetailProps](govite.PageHandlerConfig[UserDetailProps]{
		EntryPoint: "page/user.tsx",
		HandleFunc: func(r *http.Request, render func(statusCode int, props UserDetailProps, opts ...govite.RenderOption) error) {
			id, err := strconv.Atoi(r.PathValue("id"))
			if err != nil {
				if err := render(http.StatusNotFound, UserDetailProps{Found: false}); err != nil {
					log.Printf("render error: %v", err)
				}
				return
			}

			for _, u := range dummyUsers {
				if u.ID == id {
					if u.Status == "Deleted" {
						if err := render(http.StatusFound, UserDetailProps{}, govite.WithRedirect("/users")); err != nil {
							log.Printf("render error: %v", err)
						}
						return
					}
					if err := render(http.StatusOK, UserDetailProps{User: u, Found: true}); err != nil {
						log.Printf("render error: %v", err)
					}
					return
				}
			}

			if err := render(http.StatusNotFound, UserDetailProps{Found: false}); err != nil {
				log.Printf("render error: %v", err)
			}
		},
	})
}
