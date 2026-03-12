package main

import (
	"log"
	"net/http"

	"github.com/war-meet/server/internal/room"
	"github.com/war-meet/server/internal/server"
)

func main() {
	hub := room.NewHub()
	handler := server.Handler(hub)
	log.Println("listening on :8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}
