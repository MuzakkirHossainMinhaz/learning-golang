package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/gorilla/mux"
)

const serverAddress = ":4000"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	router := newRouter()
	server := &http.Server{
		Addr:              serverAddress,
		Handler:           requestLogger(router),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Ctrl+C cancels this context so the server can shut down cleanly.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	serverErrors := make(chan error, 1)
	go func() {
		fmt.Printf("Listening on http://localhost%s\n", serverAddress)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("start HTTP server: %w", err)
	case <-ctx.Done():
		fmt.Println("\nShutting down server...")
	}

	// Give active requests time to finish before the process exits.
	shutdownContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownContext); err != nil {
		return fmt.Errorf("shut down HTTP server: %w", err)
	}

	if err := <-serverErrors; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("HTTP server stopped unexpectedly: %w", err)
	}
	return nil
}

func newRouter() *mux.Router {
	router := mux.NewRouter()
	router.HandleFunc("/", serveHome).Methods(http.MethodGet)
	router.HandleFunc("/health", serveHealth).Methods(http.MethodGet)
	router.HandleFunc("/hello/{name}", serveHello).Methods(http.MethodGet)
	router.HandleFunc("/posts/{id:[0-9]+}", servePost).Methods(http.MethodGet)
	router.HandleFunc("/search", serveSearch).Methods(http.MethodGet)
	router.NotFoundHandler = http.HandlerFunc(serveNotFound)
	return router
}

func serveHome(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintln(w, "<h1>Welcome to the Go modules lesson</h1>")
	fmt.Fprintln(w, "<p>Try /hello/Go, /posts/42, /search?q=modules, or /health.</p>")
}

func serveHealth(w http.ResponseWriter, _ *http.Request) {
	writeText(w, http.StatusOK, "OK")
}

func serveHello(w http.ResponseWriter, request *http.Request) {
	// Gorilla Mux extracts named path segments for use in handlers.
	name := mux.Vars(request)["name"]
	writeText(w, http.StatusOK, "Hello, "+name+"!")
}

func servePost(w http.ResponseWriter, request *http.Request) {
	postID := mux.Vars(request)["id"]
	writeText(w, http.StatusOK, "Requested post ID: "+postID)
}

func serveSearch(w http.ResponseWriter, request *http.Request) {
	// Query parameters are read from the URL; Get returns the first value.
	query := request.URL.Query().Get("q")
	if query == "" {
		http.Error(w, "missing required query parameter: q", http.StatusBadRequest)
		return
	}
	writeText(w, http.StatusOK, "Search query: "+query)
}

func serveNotFound(w http.ResponseWriter, request *http.Request) {
	http.Error(w, "route not found: "+request.URL.Path, http.StatusNotFound)
}

func writeText(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	fmt.Fprintln(w, message)
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		// Middleware wraps handlers to add behavior shared by every route.
		log.Printf("%s %s", request.Method, request.URL.Path)
		next.ServeHTTP(w, request)
	})
}

/*
Module notes:

- go.mod declares this module's import path, Go version, and direct dependencies.
- github.com/gorilla/mux is a third-party module imported by its package path.
- go.sum records checksums so downloaded module contents can be verified.
- A module can contain multiple packages in subdirectories. Each package can
  be imported by appending its directory to the module path; exported names
  start with an uppercase letter.
- go.mod may also list indirect dependencies required by direct dependencies.
- Useful commands (run from this module's directory):
    go mod init example.com/my/module
    go get github.com/gorilla/mux@v1.8.1
    go mod tidy
    go list -m all
    go mod verify
    go run ./packages-demo
- Commit go.mod and go.sum so other developers can resolve the same dependencies.
*/
