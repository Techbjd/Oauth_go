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

type Client struct {
	Client_ID    string   `json:"client_id"`
	RedirectUrls []string `json:"redirect_urls"`
}

var clients = map[string]Client{
	"client1": Client{
		Client_ID:    "client1",
		RedirectUrls: []string{"http://localhost:3000/callback"},
	},
}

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
