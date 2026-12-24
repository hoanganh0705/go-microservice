package rpc

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"connectrpc.com/connect"
	"github.com/hoanganh0705/go-microservice/internal/platform/tenant"
)

// unlike normal middleware, interceptors are used to wrap rpc invocations or rpc handling. In this file, instead of putting request ID, logging, and error handling in every rpc method, we put those responsibilities in interceptors. This makes the code cleaner and easier to maintain. Interceptors can be used on both the client and server side, allowing for consistent behavior across the entire system.

// requestID makes sure a call has an ID, on both sides. It comes from the caller's
// header, else from the context, else it's new.

// unary means one request, one response. ConnectRPC also supports streaming, which is more complex and not needed for Pulse.
// this function just modify the request header to include the request ID, and then call the next function in the chain. It also adds the request ID to the context, so that it can be accessed later in the call chain.
// this is called function wrapping, and it's a common pattern in Go for adding functionality to existing functions without modifying them directly.

// the outer function creates and returns an interceptor function, which is the inner function. The inner function takes the next function in the chain as an argument, and returns a new function that wraps the next function. This allows us to add functionality before and after the next function is called, without modifying the next function directly.
func requestID() connect.UnaryInterceptorFunc {
	// this is the interceptor function that will be called for each unary RPC call. It takes the next function in the chain as an argument, and returns a new function that wraps the next function.
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		// this is actually the function that will be called for each unary RPC call. It takes the context and request as arguments, and returns the response and error.
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			id := cmp.Or(req.Header().Get(HeaderRequestId), RequestId(ctx)) //cmp.Or returns the first non-empty string from its arguments. In this case, it checks the request header for the request ID, and if it's not present, it checks the context for the request ID. If neither is present, it will return an empty string.
			if id == "" {
				id = NewRequestId()
			}
			req.Header().Set(HeaderRequestId, id)
			return next(WithRequestId(ctx, id), req)
		}
	}
}

// logging writes one line for every call a handler serves, and for every call a
// client makes that fails: the procedure, the code and how long it took.
func logging(log *slog.Logger) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			start := time.Now()
			res, err := next(ctx, req)
			code, failed := classify(err)
			attrs := []any{
				"procedure", req.Spec().Procedure,
				"code", code,
				"ms", time.Since(start).Milliseconds(),
				"request_id", RequestId(ctx),
			}
			if id, ok := tenant.From(ctx); ok {
				attrs = append(attrs, "tenant", id)
			}
			server := !req.Spec().IsClient // we can tell if this is a server or client call by checking the request spec. If it's not a client call, then it's a server call. We can do this because connectrpc uses the same request spec for both client and server calls, and it sets the IsClient field to true for client calls and false for server calls.
			switch {
			case failed:
				log.ErrorContext(ctx, "rpc failed", append(attrs, "err", err.Error())...)
			case server:
				log.InfoContext(ctx, "rpc", attrs...)
			}
			if server && code == connect.CodeInternal.String() {
				err = internal()
			}
			// A handler that ran out of time says so with its code, like a client does
			if server && errors.Is(err, context.DeadlineExceeded) {
				err = connect.NewError(connect.CodeDeadlineExceeded, err)
			}
			return res, err
		}
	}
}

// classify names how a call ended, and says whether our side failed: a bug, a
// dependency that's down, a deadline. An error with no code counts as internal.
func classify(err error) (code string, failed bool) {
	switch c := connect.CodeOf(err); {
	case err == nil:
		return "ok", false
	case errors.Is(err, context.Canceled):
		return connect.CodeCanceled.String(), false
	case errors.Is(err, context.DeadlineExceeded):
		return connect.CodeDeadlineExceeded.String(), false
	case c == connect.CodeUnknown, c == connect.CodeInternal:
		return connect.CodeInternal.String(), true
	case c == connect.CodeUnavailable, c == connect.CodeDeadlineExceeded:
		return c.String(), true
	default:
		return c.String(), false
	}
}

// internal is all a caller hears about a failure that's ours. The details stay in our log.
func internal() error {
	return connect.NewError(connect.CodeInternal, errors.New("internal error"))
}

// recovered turns a panic in a handler into an internal error, and logs the stack.
func recovered(log *slog.Logger) connect.HandlerOption {
	return connect.WithRecover(func(ctx context.Context, spec connect.Spec, _ http.Header, p any) error {
		log.ErrorContext(ctx, "panic", "procedure", spec.Procedure, "panic", fmt.Sprint(p),
			"stack", string(debug.Stack()), "request_id", RequestId(ctx))
		return internal()
	})
}

// deadline gives a call at most d. A caller with less time left keeps its own deadline.
func deadline(d time.Duration) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			ctx, cancel := context.WithTimeout(ctx, d)
			defer cancel()
			return next(ctx, req)
		}
	}
}
