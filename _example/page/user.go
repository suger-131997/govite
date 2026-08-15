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
		HandleFunc: func(r *http.Request, res *govite.Response, head *govite.Head, render func(props UserDetailProps) error) {
			id, err := strconv.Atoi(r.PathValue("id"))
			if err != nil {
				res.SetStatusCode(http.StatusNotFound)
				if err := render(UserDetailProps{Found: false}); err != nil {
					log.Printf("render error: %v", err)
				}
				return
			}

			for _, u := range dummyUsers {
				if u.ID == id {
					if u.Status == "Deleted" {
						res.Redirect("/users", http.StatusFound)
						if err := render(UserDetailProps{}); err != nil {
							log.Printf("render error: %v", err)
						}
						return
					}
					if err := render(UserDetailProps{User: u, Found: true}); err != nil {
						log.Printf("render error: %v", err)
					}
					return
				}
			}

			res.SetStatusCode(http.StatusNotFound)
			if err := render(UserDetailProps{Found: false}); err != nil {
				log.Printf("render error: %v", err)
			}
		},
	})
}
