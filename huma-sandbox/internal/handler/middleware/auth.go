package middleware

import "github.com/danielgtaylor/huma/v2"

func AuthMiddleware(ctx huma.Context, next func(ctx huma.Context)) {
	//nolint:godox // session check is not implemented yet
	// TODO: Check the session cookie to see if the user is logged in
	_, _ = huma.ReadCookie(ctx, "session")

	next(ctx)
}
