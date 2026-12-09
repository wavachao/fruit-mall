package main

import (
	"log"

	"fruitmall/internal/app"
)

// Thin compatibility wrapper delegating to internal/app so `go run ./server`
// and `go build ./server` continue to work alongside `cmd/server`.
func main() {
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
