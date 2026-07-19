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
		HandleFunc: func(r *http.Request, render func(ctx context.Context, props UserDetailProps)) {
			ctx := r.Context()

			id, err := strconv.Atoi(r.PathValue("id"))
			if err != nil {
				render(govite.WithStatusCode(ctx, http.StatusNotFound), UserDetailProps{Found: false})
				return
			}

			for _, u := range dummyUsers {
				if u.ID == id {
					render(ctx, UserDetailProps{User: u, Found: true})
					return
				}
			}

			render(govite.WithStatusCode(ctx, http.StatusNotFound), UserDetailProps{Found: false})
		},
	})
}
