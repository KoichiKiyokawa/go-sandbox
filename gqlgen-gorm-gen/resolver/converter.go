package resolver

import (
	"gqlgen-gorm-gen/graph/model"
	"gqlgen-gorm-gen/infra/db/dbmodel"
	"strconv"
)

func convertToUserResponse(user *dbmodel.User) *model.User {
	if user == nil {
		return nil
	}

	return &model.User{
		ID:    strconv.Itoa(user.ID),
		Name:  user.Name,
		Email: user.Email,
	}
}

func convertToPostResponse(post *dbmodel.Post, author *model.User) *model.Post {
	if post == nil {
		return nil
	}

	return &model.Post{
		ID:      strconv.Itoa(post.ID),
		Title:   post.Title,
		Content: post.Content,
		Author:  author,
	}
}
