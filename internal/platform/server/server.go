<<<<<<< HEAD
// Package server is the HTTP server every Pulse service runs: health checks,
// timeouts and a graceful shutdown.
=======
>>>>>>> origin/main
package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"time"
)

<<<<<<< HEAD
// A Check returns an error when something the service depends on can't serve.
type Check func(ctx context.Context) error

// Server serves a service's routes, plus /healthz and /readyz.
type Server struct {
	log    *slog.Logger
	mux    *http.ServeMux
	checks map[string]Check
}

// New returns a server that already answers /healthz and /readyz.
func New(log *slog.Logger) *Server {
	s := &Server{log: log, mux: http.NewServeMux(), checks: map[string]Check{}}
	s.mux.HandleFunc("GET /healthz", s.healthz)
=======
// this is the full flow of incoming requests to the server:

// A check returns an error when something the service depends on is not working. For example, a database connection check would return an error if the database is down.
type Check func(ctx context.Context) error // this is a function custom type

// Server serves a service's routes, plus /healthz and /readyz
type Server struct {
	log 		*slog.Logger
	mux 		*http.ServeMux // this is the http multiplexer that routes incoming requests to the appropriate handler based on the request's URL path and method
	checks      map[string]Check // this is a map of health checks that the server will run when the /readyz endpoint is called. Each check is identified by a name, and the check itself is a function that takes a context and returns an error if the check fails
}

// New returns a server that already answers /healthz and /readyz
func New(log *slog.Logger) *Server {
	s := &Server{
		log: log,
		mux: http.NewServeMux(),
		checks: make(map[string]Check),// define the map like this will avoid panics when adding checks, because the map is initialized and ready to use and if we check the type it will return an empty map, in contrast if we declare it like: var m map[string]Check, then m["postgres"] = db.Ping would panic because the map is nil
	}
	s.mux.HandleFunc("GET /healthz", s.healthz)// go http.ServeMux.HandleFunc registers the handler function for the given pattern. In this case, it registers the healthz handler function for the GET method and the /healthz path. When a request is made to /healthz, the healthz function will be called to handle the request
>>>>>>> origin/main
	s.mux.HandleFunc("GET /readyz", s.readyz)
	return s
}

<<<<<<< HEAD
// healthz says the process is alive. It checks nothing else, on purpose.
=======
// healthz says the process is alive. It does not check if the service is ready to serve requests. It checks nothing else on purpose
// http.ResponseWriter is an interface that allows us to write HTTP responses. It provides methods for setting headers, writing the response body, and sending the response to the client. http.Request is a struct that represents an HTTP request. It contains information about the request, such as the method, URL, headers, and body. The healthz function uses these parameters to send a JSON response with a status of "ok" and an HTTP status code of 200 (OK) to indicate that the service is alive.
>>>>>>> origin/main
func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

<<<<<<< HEAD
// readyz runs every check. It answers 503, and says what's down, when one fails.
func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
=======
// readyz runs every check. It answers 503, and says what's down, when one fails
// when we handle a function we can either use mux.HandleFunc or mux.Handle. HandleFunc takes a function with the signature func(http.ResponseWriter, *http.Request) and wraps it in an http.HandlerFunc, which is an adapter that allows us to use a function as an http.Handler. Handle takes an http.Handler, which is an interface that has a ServeHTTP method. In this case, we use HandleFunc because we want to define the readyz handler as a function that takes a ResponseWriter and a Request. For example, mux.HandleFunc("/readyz", s.readyz) is equivalent to mux.Handle("/readyz", http.HandlerFunc(s.readyz)). The difference is that HandleFunc is more convenient when we want to define the handler as a function, while Handle is more flexible when we want to use a custom type that implements the http.Handler interface.
func (s *Server) readyz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2* time.Second)
	defer cancel()
	// we use map here instead of struct because we don't know the number of checks at compile time. We use len(s.checks) to preallocate the map with the right size, so we don't have to resize it later. This is a performance optimization that avoids unnecessary memory allocations and copies. The map is used to store the results of each check, with the check name as the key and the check result ("ok" or "down") as the value. By the way the map is not thread-safe, but we don't need to worry about that because the readyz handler is called sequentially for each request, and we don't modify the checks map after the server is started. And also this api response is small and fast, so we don't need to worry about performance here.
>>>>>>> origin/main
	status, res := http.StatusOK, make(map[string]string, len(s.checks))
	for name, check := range s.checks {
		res[name] = "ok"
		if err := check(ctx); err != nil {
<<<<<<< HEAD
			s.log.WarnContext(ctx, "not ready", "check", name, "err", err)
=======
			s.log.WarnContext(ctx, "not ready", "check", name, "error", err)
>>>>>>> origin/main
			status, res[name] = http.StatusServiceUnavailable, "down"
		}
	}
	writeJSON(w, status, res)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

<<<<<<< HEAD
// Handle adds a route. The pattern is net/http's, like "GET /v1/users/{id}".
func (s *Server) Handle(pattern string, h http.Handler) {
	s.mux.Handle(pattern, h)
}

// AddCheck makes /readyz depend on check. Call it before Run.
=======
// Handle adds a route. The pattern is net/http's like "GET /v1/users/{id}"
// we do this because we want to use the same mux for all the routes, including the health checks and the service's own routes. This way we can have a single entry point for all the requests, and we can also add middleware to the mux if we want to. For example, we could add logging, authentication, or rate limiting middleware to the mux, and it would apply to all the routes, including the health checks. This is a common pattern in Go web services, where we use a single mux to handle all the routes and apply middleware to it. TLDR: we want other packages to interact with Server abstraction instead of directly accessing its internal mux field
func (s *Server) Handle(pattern string, handler http.Handler) {
	s.mux.Handle(pattern, handler)
}

// AddCheck makes /readyz depend on the check. Call it befor Run
>>>>>>> origin/main
func (s *Server) AddCheck(name string, check Check) {
	s.checks[name] = check
}

<<<<<<< HEAD
// ServeHTTP makes the server a handler itself, so a test can call it without a network.
=======
// Serve HTTP makes the server a handler itself, so a test can call it without a network
// the reason we implement ServeHTTP is to make the Server type itself an http.Handler. This allows us to use the Server as a handler in other contexts, such as testing or embedding it in another server. By implementing ServeHTTP, we can pass the Server directly to http.ListenAndServe or use it in tests without needing to start a real HTTP server. This is useful for unit testing, where we want to test the behavior of the server without making actual network requests. It also allows us to compose servers together, where one server can delegate requests to another server by calling its ServeHTTP method.
// TDDR: Handler intertface is a contract that requires the implementation of the ServeHTTP method. By implementing this method to satisfy required signature, we can use the Server type as an http.Handler, which allows us to handle HTTP requests and responses in a standardized way. This is a common pattern in Go web development, where we define custom types that implement the http.Handler interface to create modular and reusable components for handling HTTP requests.
>>>>>>> origin/main
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

<<<<<<< HEAD
// Run serves on addr until ctx is done. Then it stops taking new requests,
// and gives the ones in flight up to grace to finish.
func (s *Server) Run(ctx context.Context, addr string, grace time.Duration) error {
	// HTTP/1.1, and HTTP/2 without TLS, on one port.
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)
	srv := &http.Server{
		Handler:           s,
		Protocols:         protocols,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
		ErrorLog:          slog.NewLogLogger(s.log.Handler(), slog.LevelWarn),
	}
=======
// Run serves on addr until ctx is done. Then it stops taking new requests and give the ones in flight up to grace to finish
func (s *Server) Run(ctx context.Context, addr string, grace time.Duration) error {
	// we create a new http.Server instance and configure it with the desired timeouts and error logging. The Handler field is set to our Server instance (s), which means that all incoming requests will be handled by our Server's ServeHTTP method. The ReadHeaderTimeout, ReadTimeout, WriteTimeout, and IdleTimeout fields are set to appropriate values to ensure that the server can handle requests efficiently and gracefully. The ErrorLog field is set to a new logger that logs warnings using our existing slog.Logger instance.
  // HTTP/1.1 and HTTP/2 without TLS, on one port
  protocols := new(http.Protocols)
  protocols.SetHTTP1(true)
  protocols.SetUnencryptedHTTP2(true)
  srv := &http.Server{
		Handler:	          s, 
    	Protocols:         protocols,
		ReadHeaderTimeout:  5 * time.Second,
		ReadTimeout:        10 * time.Second,
		WriteTimeout:       30 * time.Second,
		IdleTimeout:        120 * time.Second,
		ErrorLog:            slog.NewLogLogger(s.log.Handler(), slog.LevelWarn),
	}

  // we create a TCP listener on the specified address (addr) using net.Listen. The address here is typically in the form of "host:port", such as ":8080" for listening on all interfaces on port 8080. If the listener cannot be created (for example, if the port is already in use), an error is returned and the function exits early.
>>>>>>> origin/main
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	s.log.Info("listening", "addr", ln.Addr().String())

	errc := make(chan error, 1)
<<<<<<< HEAD
	go func() { errc <- srv.Serve(ln) }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
=======

	go func() {
    errc <- srv.Serve(ln) // we need to use go routine here because srv.Serve is a blocking call that will run indefinitely until the server is shut down or encounters an error. By running it in a separate goroutine, we allow the main function to continue executing and handle other tasks, such as waiting for a shutdown signal. The error returned by srv.Serve (if any) is sent to the errc channel, which allows the main function to receive and handle it appropriately. Serve start accepting incoming connections on the listener (ln) and dispatching them to the server's handler (s). It will block until the server is shut down or encounters an error. When the server is shut down gracefully, srv.Serve will return http.ErrServerClosed, which we can handle in the main function to determine if the shutdown was expected or if there was an actual error.
  }()

  select {
    case err := <-errc:
      return err
    case <-ctx.Done():// ctx.Done() returns a channel that is closed when the context is canceled or times out. This allows us to wait for a shutdown signal (like SIGINT or SIGTERM) and initiate the graceful shutdown process. When the context is canceled, we proceed to shut down the server gracefully, allowing in-flight requests to complete within the specified grace period.
>>>>>>> origin/main
	}

	s.log.Info("shutting down", "grace", grace.String())
	sctx, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()
	if err := srv.Shutdown(sctx); err != nil {
		return err
	}
<<<<<<< HEAD
	s.log.Info("stopped")
	return nil
}
=======
	s.log.Info("graceful shutdown complete")
	return nil
}
>>>>>>> origin/main
