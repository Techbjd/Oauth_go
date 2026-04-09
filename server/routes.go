package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/markbates/goth/gothic"
)

func (s *Server) RegisterRoutes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Get("/auth/{provider}", s.BeginAuthHandler)

	r.Get("/auth/{provider}/callback", s.getAuthRoutes)

	return r
}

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
