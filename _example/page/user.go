package page

import (
	"context"
	"net/http"

	"github.com/suger-131997/govite"
)

type UserDetailProps struct {
	User  User `json:"user"`
	Found bool `json:"found"`
}

type UserPageInput struct {
	ID int `path:"id"`
}

func NewUserHandler() *govite.PageHandler[UserPageInput, UserDetailProps] {
	return govite.NewPageHandler[UserPageInput, UserDetailProps](govite.PageHandlerConfig[UserPageInput, UserDetailProps]{
		EntryPoint: "page/user.tsx",
		HandleFunc: func(ctx context.Context, in UserPageInput, res *govite.Response, doc *govite.Document) (UserDetailProps, error) {
			for _, u := range dummyUsers {
				if u.ID == in.ID {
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
