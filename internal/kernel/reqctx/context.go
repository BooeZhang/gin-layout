package reqctx

import "context"

type CurrentUser struct {
	UserID  int64
	Account string
	Roles   []string
}

type contextKey string

const (
	userKey    contextKey = "current-user"
	tokenKey   contextKey = "current-token"
	requestKey contextKey = "request-id"

	RequestIDHeader = "X-Request-ID"
)

func WithCurrentUser(ctx context.Context, u CurrentUser) context.Context {
	return context.WithValue(ctx, userKey, u)
}

func User(ctx context.Context) (CurrentUser, bool) {
	u, ok := ctx.Value(userKey).(CurrentUser)
	return u, ok
}

func WithCurrentToken(ctx context.Context, raw string) context.Context {
	return context.WithValue(ctx, tokenKey, raw)
}

func CurrentToken(ctx context.Context) (string, bool) {
	raw, ok := ctx.Value(tokenKey).(string)
	return raw, ok
}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestKey, id)
}

func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestKey).(string)
	return id
}
