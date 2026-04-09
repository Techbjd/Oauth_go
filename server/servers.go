<<<<<<< HEAD
=======
// Package server provides the HTTP server implementation for the OAuth authentication server.
// It handles route registration and delegates OAuth authentication to the auth package.
>>>>>>> docs
package server

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/markbates/goth/gothic"
)

<<<<<<< HEAD
=======
// ServerInterface defines the contract for the HTTP server.
// It requires RegisterRoutes to return an http.Handler and BeginAuthHandler to handle OAuth initiation.
>>>>>>> docs
type ServerInterface interface {
	RegisterRoutes() http.Handler
	BeginAuthHandler(w http.ResponseWriter, r *http.Request)
}

<<<<<<< HEAD
type Server struct{}

=======
// Server is the main HTTP server struct for the auth-server.
// It implements ServerInterface and provides OAuth authentication endpoints.
type Server struct{}

// NewServer creates and returns a new Server instance.
// The returned Server is ready to register routes and start handling requests.
>>>>>>> docs
func NewServer() *Server {
	return &Server{}
}

<<<<<<< HEAD
=======
// BeginAuthHandler initiates the OAuth authentication flow for the given provider.
// It extracts the provider from the URL path parameter and delegates to gothic.BeginAuthHandler
// which redirects the user to the OAuth provider's authorization page.
//
// Example: GET /auth/google initiates Google OAuth flow
>>>>>>> docs
func (s *Server) BeginAuthHandler(w http.ResponseWriter, r *http.Request) {
	provider := chi.URLParam(r, "provider")
	r = r.WithContext(context.WithValue(context.Background(), "provider", provider))
	gothic.BeginAuthHandler(w, r)
}
