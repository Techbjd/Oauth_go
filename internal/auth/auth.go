<<<<<<< HEAD
=======
// Package auth provides OAuth authentication configuration and initialization.
// It sets up the session store and OAuth providers for the authentication server.
>>>>>>> docs
package auth

import (
	"fmt"
	"log"
	"os"

	"github.com/gorilla/sessions"
	"github.com/joho/godotenv"
	"github.com/markbates/goth"
	"github.com/markbates/goth/gothic"
	"github.com/markbates/goth/providers/google"
)

<<<<<<< HEAD
const (
	key    = "randomstring"
	MaxAge = 3600
	IsProd = false
)

=======
// Session configuration constants
const (
	// key is the secret key used to sign session cookies
	key = "randomstring"
	// MaxAge is the session cookie expiration time in seconds (1 hour)
	MaxAge = 3600
	// IsProd indicates whether the server is running in production mode
	// When false, cookie security settings are relaxed for local development
	IsProd = false
)

// NewAuth initializes the authentication system by:
// 1. Loading environment variables from .env file
// 2. Creating a cookie-based session store
// 3. Configuring the Google OAuth provider
//
// Required environment variables:
//   - GOOGLE_CLIENT_ID: OAuth client ID from Google Cloud Console
//   - GOOGLE_CLIENT_SECRET: OAuth client secret from Google Cloud Console
//
// The session store is configured with:
//   - 1 hour expiration time
//   - Path set to "/" for cookie availability across all routes
//   - HttpOnly flag for XSS protection
//   - Secure flag disabled for local development (enable in production)
//
// Google OAuth is configured with:
//   - Callback URL: http://localhost:8080/auth/google/callback
//   - Scopes: email (requests user's email address)
>>>>>>> docs
func NewAuth() {
	err := godotenv.Load()

	if err != nil {
		log.Fatal("Error loading .env file")
	}
	googleClientId := os.Getenv("GOOGLE_CLIENT_ID")
	googleClientSecret := os.Getenv("GOOGLE_CLIENT_SECRET")
	fmt.Println("Google Client ID:", googleClientId)
	fmt.Println("Google Client Secret:", googleClientSecret)

	store := sessions.NewCookieStore([]byte(key))

	store.MaxAge(MaxAge)
	store.Options.Path = "/"
	store.Options.HttpOnly = true
	store.Options.Secure = IsProd

	gothic.Store = store
	goth.UseProviders(
		google.New(googleClientId, googleClientSecret, "http://localhost:8080/auth/google/callback"),
	)
}
