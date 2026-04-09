<<<<<<< HEAD
=======
// Package main is the entry point for the OAuth authentication server.
// It initializes the server, loads configuration, and starts the HTTP listener.
>>>>>>> docs
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Techbjd/auth-server/internal/auth"
	"github.com/Techbjd/auth-server/server"
	"github.com/joho/godotenv"
)

<<<<<<< HEAD
type Client struct {
	Client_ID    string   `json:"client_id"`
	RedirectUrls []string `json:"redirect_urls"`
}

=======
// Client represents an OAuth client that can authenticate users.
// In a production system, this would be stored in a database.
type Client struct {
	// Client_ID is the unique identifier for the client
	Client_ID string `json:"client_id"`
	// RedirectUrls are allowed callback URLs for the client
	RedirectUrls []string `json:"redirect_urls"`
}

// clients is a map of registered OAuth clients.
// Key is the client ID, value is the Client struct.
// This is a placeholder for database-backed client storage.
>>>>>>> docs
var clients = map[string]Client{
	"client1": Client{
		Client_ID:    "client1",
		RedirectUrls: []string{"http://localhost:3000/callback"},
	},
}

<<<<<<< HEAD
=======
// main is the entry point of the application.
//
// It performs the following steps:
// 1. Loads environment variables from .env file
// 2. Reads PORT and SERVER_NAME from environment (with defaults)
// 3. Initializes the auth package (sets up OAuth providers and session store)
// 4. Creates a new server and registers routes
// 5. Starts listening on the specified port
//
// Environment variables (loaded from .env):
//   - PORT: Server port (default: "8080")
//   - SERVER_NAME: Display name for the server (default: "auth-server")
//   - GOOGLE_CLIENT_ID: Google OAuth client ID
//   - GOOGLE_CLIENT_SECRET: Google OAuth client secret
//
// Example .env file:
//
//	PORT=8080
//	SERVER_NAME=auth-server
//	GOOGLE_CLIENT_ID=your-client-id
//	GOOGLE_CLIENT_SECRET=your-client-secret
//
// The server exposes the following endpoints:
//   - GET /auth/{provider} - Initiate OAuth (e.g., /auth/google)
//   - GET /auth/{provider}/callback - Handle OAuth callback
>>>>>>> docs
func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	port := os.Getenv("PORT")
	serverName := os.Getenv("SERVER_NAME")

	if port == "" {
		port = "8080"
	}
	if serverName == "" {
		serverName = "auth-server"
	}

	auth.NewAuth()

	srv := server.NewServer()
	router := srv.RegisterRoutes()

	fmt.Printf("%s running on http://localhost:%s\n", serverName, port)
	err = http.ListenAndServe(":"+port, router)
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}
