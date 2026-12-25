package main

import (
	"fmt"
	"gqlgen-gorm-gen/infra/db"
	"gqlgen-gorm-gen/infra/db/dbmodel"
	"gqlgen-gorm-gen/infra/db/query"
)

func main() {
	gormdb, err := db.Open("dev.db")
	if err != nil {
		panic(err)
	}

	q := query.Use(gormdb)

	for i := 1; i <= 10; i++ {
		user := &dbmodel.User{
			Name:  fmt.Sprintf("user%d", i),
			Email: fmt.Sprintf("user%d@example.com", i),
		}
		for j := 1; j <= 100; j++ {
			user.Posts = append(user.Posts, dbmodel.Post{
				Title:   fmt.Sprintf("post%d", j),
				Content: fmt.Sprintf("content%d", j),
			})
		}

		if err := q.User.Create(user); err != nil {
			panic(err)
		}
	}
}
