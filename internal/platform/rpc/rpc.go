package rpc

import (
	"log/slog"
	"net/http"
	"time"

	"connectrpc.com/connect"
	"github.com/hoanganh0705/go-microservice/internal/platform/authn"
)

// we can call many methods here from interceptors.go because that file is in the same package, even though it's in a different directory. This is a Go feature that allows for better organization of code while still keeping related functionality together.

// HandlerOptions is what every Pulse handler is built with: a request ID,
// a log line per call, and a panic turned into an internal error.
func HandlerOptions(log *slog.Logger, tokens *authn.Verifier) connect.HandlerOption {
	return connect.WithHandlerOptions(
		connect.WithInterceptors(requestID(), authenticate(log, tokens), logging(log)),
		recovered(log),
	)
}

// DefaultTimeout is how long a call to another service may take.
const DefaultTimeout = 2 * time.Second

// NewClient builds a generated client for the service at baseURL. Its calls carry
// the request ID on, give up after DefaultTimeout, and log when they fail.
// we use generics any here because different generated Connectrpc clients have different types, and we want to be able to use this function with any of them.
func NewClient[T any](
	newClient func(connect.HTTPClient, string, ...connect.ClientOption) T, baseURL string, log *slog.Logger,
) T {
	return newClient(httpClient, baseURL,
		connect.WithInterceptors(requestID(), bearer(), logging(log), deadline(DefaultTimeout)))
}

// httpClient speaks HTTP/2 without TLS, so every call to a service shares one connection.
var httpClient = newHTTPClient()

func newHTTPClient() *http.Client {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.Protocols = new(http.Protocols)
	t.Protocols.SetUnencryptedHTTP2(true)
	return &http.Client{Transport: t}
}
