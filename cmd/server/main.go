package main

import (
	"log"
	"net/http"
	"os"

	"wp/internal/routes"
)

func main() {
	r := routes.SetupRouter()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Sunucu çalışıyor :%s...", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
