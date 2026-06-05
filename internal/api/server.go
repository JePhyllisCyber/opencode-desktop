package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/JePhyllisCyber/AutoAgent/internal/app"
)

// Server is the HTTP + WebSocket server for the desktop client
type Server struct {
	app      *app.App
	hub      *WebSocketHub
	handlers *Handlers
	server   *http.Server
	addr     string
}

// NewServer creates a new API server.
// Default addr is "127.0.0.1:47891" (localhost only for security).
func NewServer(app *app.App, addr string) *Server {
	hub := NewWebSocketHub()
	handlers := NewHandlers(app, hub)

	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Register all API routes
	handlers.RegisterRoutes(mux)

	// Wrap with CORS middleware
	corsMux := corsMiddleware(mux)

	return &Server{
		app:      app,
		hub:      hub,
		handlers: handlers,
		server: &http.Server{
			Addr:              addr,
			Handler:           corsMux,
			ReadHeaderTimeout: 10 * time.Second,
		},
		addr: addr,
	}
}

// Start begins serving the API and WebSocket connections
func (s *Server) Start(ctx context.Context) error {
	// Start the WebSocket hub
	go s.hub.Run()

	// Bridge pubsub events to WebSocket
	go BridgePubSub(ctx, s.app, s.hub)

	// Start HTTP server in a goroutine
	go func() {
		slog.Info("Desktop API server starting", "addr", s.addr)
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("API server error", "error", err)
		}
	}()

	// Wait for context cancellation
	<-ctx.Done()
	return s.Shutdown()
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown() error {
	slog.Info("Desktop API server shutting down")
	s.hub.Shutdown()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return s.server.Shutdown(ctx)
}

// Addr returns the address the server is listening on
func (s *Server) Addr() string {
	return s.addr
}

// Hub returns the WebSocket hub for external access
func (s *Server) Hub() *WebSocketHub {
	return s.hub
}

// corsMiddleware wraps an http.Handler with CORS headers
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "86400")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
