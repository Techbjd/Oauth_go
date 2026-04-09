<<<<<<< HEAD
=======
// Package server handles HTTP routing for the OAuth authentication server.
// It provides endpoints for initiating OAuth flows and handling callbacks.
>>>>>>> docs
package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/markbates/goth/gothic"
)

<<<<<<< HEAD
=======
// RegisterRoutes sets up all HTTP routes for the server.
// It returns an http.Handler configured with the following routes:
//
//   - GET /auth/{provider} - Initiates OAuth authentication with the specified provider
//   - GET /auth/{provider}/callback - Handles the OAuth callback from the provider
//
// The router also includes logging middleware for debugging.
>>>>>>> docs
func (s *Server) RegisterRoutes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/auth/{provider}", s.BeginAuthHandler)

	r.Get("/auth/{provider}/callback", s.getAuthRoutes)

	return r
}

<<<<<<< HEAD
=======
// getAuthRoutes handles the OAuth callback after the user has authenticated with the provider.
// It completes the authentication by exchanging the authorization code for user credentials.
//
// The function:
// 1. Extracts the provider from the URL path
// 2. Calls gothic.CompleteUserAuth to exchange the code for tokens and user info
// 3. Returns the user data in the response (for debugging purposes)
//
// On success, the user struct contains: Name, Email, NickName, AvatarURL, AccessToken, RefreshToken, etc.
// On error, it returns an error message in the response body.
>>>>>>> docs
func (s *Server) getAuthRoutes(w http.ResponseWriter, r *http.Request) {

	provider := chi.URLParam(r, "provider")
	r = r.WithContext(context.WithValue(context.Background(), "provider", provider))
	user, err := gothic.CompleteUserAuth(w, r)
	if err != nil {
		fmt.Println("Auth error:", err)
		fmt.Fprintf(w, "Error: %v", err)
		return
	}
	fmt.Println("User logged in:", user)
	fmt.Fprintf(w, "User: %v", user)
	// http.Redirect(w, r, "http://localhost:5173", http.StatusTemporaryRedirect)
}
