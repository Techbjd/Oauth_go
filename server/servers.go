package server

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/markbates/goth/gothic"
)

type ServerInterface interface {
	RegisterRoutes() http.Handler
	BeginAuthHandler(w http.ResponseWriter, r *http.Request)
}

type Server struct{}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) BeginAuthHandler(w http.ResponseWriter, r *http.Request) {
	provider := chi.URLParam(r, "provider")
	r = r.WithContext(context.WithValue(context.Background(), "provider", provider))
	gothic.BeginAuthHandler(w, r)
}
