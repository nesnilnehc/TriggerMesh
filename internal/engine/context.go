package engine

import "context"

type requestIDKey struct{}

// WithRequestID carries trigger correlation to a CI adapter without exposing API credentials.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

// RequestID returns the gateway correlation identifier, if present.
func RequestID(ctx context.Context) string {
	id, ok := ctx.Value(requestIDKey{}).(string)
	if !ok {
		return ""
	}
	return id
}
