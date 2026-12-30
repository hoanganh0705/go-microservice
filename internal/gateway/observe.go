package gateway

import (
	"net/http"
	"time"

<<<<<<< HEAD
	"github.com/dev-marker/pulse/internal/platform/rpc"
)

=======
	"github.com/hoanganh0705/go-microservice/internal/platform/rpc"
)

// we can see this observe as a middleware that wraps the HTTP handler to add request ID and logging functionality. It generates a new request ID for each incoming request, sets it in the response header, and logs the request details along with the response status and duration. The recorder struct is used to capture the status code written by the handler for logging purposes.
>>>>>>> origin/main
// observe gives every request an ID of our own, and writes one log line when it's done.
func (a *API) observe(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start, id := time.Now(), rpc.NewRequestID()
		w.Header().Set(rpc.HeaderRequestID, id)
		rec := &recorder{ResponseWriter: w, status: http.StatusOK}
<<<<<<< HEAD
=======
		// execute the next handler with the request ID added to the context, and record the response status
>>>>>>> origin/main
		next.ServeHTTP(rec, r.WithContext(rpc.WithRequestID(r.Context(), id)))
		a.log.InfoContext(r.Context(), "http", "method", r.Method, "path", r.URL.Path,
			"status", rec.status, "ms", time.Since(start).Milliseconds(), "request_id", id)
	})
}

// recorder remembers the status a handler wrote, for the log line.
type recorder struct {
	http.ResponseWriter
	status int
}

func (r *recorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
<<<<<<< HEAD
}
=======
}	
>>>>>>> origin/main
