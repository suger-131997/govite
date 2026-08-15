package govite

import (
	"net/http"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestResponse(t *testing.T) {
	tests := []struct {
		name string
		do   func(res *Response)
		want Response
	}{
		{
			"defaults",
			func(res *Response) {},
			Response{statusCode: http.StatusOK},
		},
		{
			"SetStatusCode",
			func(res *Response) {
				res.SetStatusCode(http.StatusNotFound)
			},
			Response{statusCode: http.StatusNotFound},
		},
		{
			"SetStatusCode overwrites the previous value",
			func(res *Response) {
				res.SetStatusCode(http.StatusNotFound)
				res.SetStatusCode(http.StatusTeapot)
			},
			Response{statusCode: http.StatusTeapot},
		},
		{
			"Redirect",
			func(res *Response) {
				res.Redirect("/users", http.StatusFound)
			},
			Response{
				statusCode: http.StatusFound,
				redirect:   Some(redirectTarget{url: "/users"}),
			},
		},
		{
			"Redirect after SetStatusCode overwrites the status code",
			func(res *Response) {
				res.SetStatusCode(http.StatusOK)
				res.Redirect("/users", http.StatusMovedPermanently)
			},
			Response{
				statusCode: http.StatusMovedPermanently,
				redirect:   Some(redirectTarget{url: "/users"}),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := newResponse()
			tt.do(res)

			if diff := cmp.Diff(tt.want, *res, cmp.AllowUnexported(Response{}, redirectTarget{}, Optional[redirectTarget]{})); diff != "" {
				t.Fatalf("(-want +got)\n%s", diff)
			}
		})
	}
}
