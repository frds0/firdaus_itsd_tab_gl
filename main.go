package main

import (
	"ciputralife-api-hc/handlers"

	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/api/v1/info/", handlers.InfoHandler)
	http.HandleFunc("/api/v1/update/", handlers.UpdateHandler)

	fmt.Println("Server Running at http://localhost:3000")
	log.Fatal(http.ListenAndServe(":3000", nil))
}
