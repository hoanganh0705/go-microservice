package gateway

import (
	"net/http"
	"time"

	"github.com/hoanganh0705/go-microservice/internal/platform/rpc"
)

// observe gives every request an ID of our own, and writes one log line when it's done.
func (a *API) observe(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start, id := time.Now(), rpc.NewRequestId()
		w.Header().Set(rpc.HeaderRequestId, id)
		rec := &recorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r.WithContext(rpc.WithRequestId(r.Context(), id)))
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
}	