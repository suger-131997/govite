package page

import (
	"context"
	"math"
	"time"

	"github.com/suger-131997/govite"
)

type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Status   string `json:"status"`
	JoinedAt string `json:"joinedAt"`
}

type UsersProps struct {
	Users       []User `json:"users"`
	CurrentPage int    `json:"currentPage"`
	TotalPages  int    `json:"totalPages"`
	TotalUsers  int    `json:"totalUsers"`
	PageSize    int    `json:"pageSize"`
}

type UsersInput struct {
	Page     int `query:"page"`
	PageSize int `query:"pageSize"`
}

func NewUsersHandler() *govite.PageHandler[UsersInput, UsersProps] {
	return govite.NewPageHandler[UsersInput, UsersProps](govite.PageHandlerConfig[UsersInput, UsersProps]{
		EntryPoint: "page/users.tsx",
		HandleFunc: func(ctx context.Context, in UsersInput, res *govite.Response, doc *govite.Document) (UsersProps, error) {
			doc.SetTitle("Go + Vite Demo: Users")

			const defaultPageSize = 10

			// クエリの値が未指定・不正値（範囲外）の場合はデフォルト値にフォールバックする。
			// 数値として解釈できない値（例: page=abc）はデコードの時点でエラーとなり、
			// このハンドラーは呼ばれず 400 Bad Request が返る。
			page := in.Page
			if page <= 0 {
				page = 1
			}

			pageSize := in.PageSize
			if pageSize <= 0 || pageSize > 50 {
				pageSize = defaultPageSize
			}

			total := len(dummyUsers)
			totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
			if page > totalPages {
				page = totalPages
			}

			start := (page - 1) * pageSize
			end := start + pageSize
			if end > total {
				end = total
			}

			return UsersProps{
				Users:       dummyUsers[start:end],
				CurrentPage: page,
				TotalPages:  totalPages,
				TotalUsers:  total,
				PageSize:    pageSize,
			}, nil
		},
	})
}

var dummyUsers = func() []User {
	names := []string{
		"Alice Johnson", "Bob Smith", "Carol Williams", "David Brown", "Eve Davis",
		"Frank Miller", "Grace Wilson", "Henry Moore", "Ivy Taylor", "Jack Anderson",
		"Karen Thomas", "Liam Jackson", "Mia White", "Noah Harris", "Olivia Martin",
		"Peter Garcia", "Quinn Martinez", "Rose Robinson", "Sam Clark", "Tina Lewis",
		"Uma Lee", "Victor Walker", "Wendy Hall", "Xavier Allen", "Yara Young",
		"Zane Hernandez", "Amy King", "Brian Wright", "Cathy Lopez", "Daniel Hill",
		"Eleanor Scott", "Felix Green", "Gina Adams", "Hank Baker", "Iris Nelson",
		"Jake Carter", "Kelly Mitchell", "Leo Perez", "Megan Roberts", "Neil Turner",
		"Oscar Phillips", "Paula Campbell", "Quinn Parker", "Rachel Evans", "Steve Edwards",
		"Tara Collins", "Ulrich Stewart", "Violet Sanchez", "Wayne Morris", "Xena Rogers",
	}
	roles := []string{"Admin", "Editor", "Viewer", "Developer", "Manager"}
	statuses := []string{"Active", "Inactive", "Pending", "Deleted"}

	users := make([]User, len(names))
	base := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	for i, name := range names {
		users[i] = User{
			ID:       i + 1,
			Name:     name,
			Email:    generateEmail(name),
			Role:     roles[i%len(roles)],
			Status:   statuses[i%len(statuses)],
			JoinedAt: base.AddDate(0, i, i*3).Format("2006-01-02"),
		}
	}
	return users
}()

func generateEmail(name string) string {
	email := ""
	lower := false
	for _, ch := range name {
		if ch == ' ' {
			email += "."
			lower = true
		} else {
			if lower || len(email) == 0 {
				if ch >= 'A' && ch <= 'Z' {
					email += string(ch + 32)
				} else {
					email += string(ch)
				}
				lower = false
			} else {
				if ch >= 'A' && ch <= 'Z' {
					email += string(ch + 32)
				} else {
					email += string(ch)
				}
			}
		}
	}
	return email + "@example.com"
}
