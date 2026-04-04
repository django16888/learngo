package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-me"
		log.Println("warning: using default JWT_SECRET; set JWT_SECRET in production")
	}

	app := NewApp(secret)
	addr := ":8080"

	log.Printf("server listening on %s", addr)
	if err := http.ListenAndServe(addr, app.Routes()); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
