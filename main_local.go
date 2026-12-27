//go:build !(js && wasm)

package main

import (
	"log"
	"net/http"
	"os"
)

// اجرای عادی (تست محلی): WEBHOOK_SECRET=test go run .
func main() {
	getenv = os.Getenv
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, newMux()))
}
