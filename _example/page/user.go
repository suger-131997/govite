package page

import (
	"context"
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
		HandleFunc: func(ctx context.Context, r *http.Request, res *govite.Response, head *govite.Head) (UserDetailProps, error) {
			id, err := strconv.Atoi(r.PathValue("id"))
			if err != nil {
				res.SetStatusCode(http.StatusNotFound)
				return UserDetailProps{Found: false}, nil
			}

			for _, u := range dummyUsers {
				if u.ID == id {
					if u.Status == "Deleted" {
						res.Redirect("/users", http.StatusFound)
						return UserDetailProps{}, nil
					}
					return UserDetailProps{User: u, Found: true}, nil
				}
			}

			res.SetStatusCode(http.StatusNotFound)
			return UserDetailProps{Found: false}, nil
		},
	})
}
