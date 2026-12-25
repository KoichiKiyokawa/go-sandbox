package resolver

import "gqlgen-gorm-gen/infra/db/query"

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

//go:generate go run github.com/99designs/gqlgen generate
type Resolver struct {
	query *query.Query
}

func NewResolver(q *query.Query) *Resolver {
	return &Resolver{query: q}
}
