package rpc

import (
	"context"
	"crypto/rand"
)

// HeaderRequestId carries a request's ID from one service to the next
const HeaderRequestId = "X-Request-Id"

type requestIdKey struct{}

// WithRequestId returns a context with the request ID set to the given value.
func WithRequestId(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIdKey{}, id)
}

// RequestId returns the ID that ctx carries, or the empty string if none is set.
func RequestId(ctx context.Context) string {
	id, _ := ctx.Value(requestIdKey{}).(string)
	return id
}

// NewRequestId returns a random ID, 25 letters and digits
func NewRequestId() string {
	return rand.Text()
}
