package main

import (
	"log"
	"net/http"

	"github.com/zaggy/go-htmx-tutorial/internal/routes"
)

func main() {
	err := routes.RegisterRoutes()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Server started on http://localhost:8080")
	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
