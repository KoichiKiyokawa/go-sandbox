package handler

import (
	"context"

	"huma-sandbox/internal/infra/storage"
)

type postHandler struct {
	storage *storage.Storage
}

func NewPostHandler(s *storage.Storage) *postHandler {
	return &postHandler{storage: s}
}

// --------------------------
// input and output structs
// --------------------------

type PostResponseBody struct {
	ID    string `json:"id"    doc:"post id"`
	Title string `json:"title" doc:"post title"`
	Body  string `json:"body"  doc:"post body"`
}

type PostListResponse struct {
	Body []PostResponseBody
}

// --------------------------
// handler funcs
// --------------------------

func (*postHandler) FindPostList(_ context.Context, _ *struct{}) (*PostListResponse, error) {
	return nil, nil //nolint:nilnil // stub, not implemented yet
}

func (*postHandler) FindPostListByUserID(_ context.Context, _ *struct {
	UserID string `doc:"user id" path:"id"`
},
) (*PostListResponse, error) {
	return nil, nil //nolint:nilnil // stub, not implemented yet
}
