package rpc

import (
	"context"
	"crypto/rand"
)

// HeaderRequestId carries a request's ID from one service to the next
// this is a custom http header that we define for our services to use. It is not a standard header, but it is a common practice to use custom headers for request IDs.
const HeaderRequestId = "X-Request-Id"

type requestIdKey struct{}// we define a custom type requestIdKey to use as the key for storing the request ID in the context. This helps avoid collisions with other context values that might use the same string key.

// WithRequestId returns a context with the request ID set to the given value.
func WithRequestId(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIdKey{}, id)// context.WithValue is a standard library function that returns a new context with the given key-value pair. In this case, we are using a custom type requestIdKey as the key to avoid collisions with other context values.
}

// RequestId returns the ID that ctx carries, or the empty string if none is set.
func RequestId(ctx context.Context) string {
	id, _ := ctx.Value(requestIdKey{}).(string)// value stored in the context is of type interface{} ( can also be seemed as any ), so we need to assert it to a string. If the assertion fails, id will be the zero value for string, which is an empty string.
	return id
}

// NewRequestId returns a random ID, 25 letters and digits
func NewRequestId() string {
	return rand.Text()
}
