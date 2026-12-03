package web

import "context"

type contextKey string

const userKey contextKey = "authenticated-user"

func withUser(ctx context.Context, u user) context.Context {
	return context.WithValue(ctx, userKey, u)
}

func userFrom(ctx context.Context) user {
	u, _ := ctx.Value(userKey).(user)
	return u
}
