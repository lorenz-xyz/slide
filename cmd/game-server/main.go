package main

import (
	"log"
	"net/http"
	"os"

	"gittea.dev/lorenz-xyz/slide/server"
	"gittea.dev/lorenz-xyz/slide/shared"
)

func main() {
	addr := os.Getenv("GAME_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("game server listening on %s", addr)
	if err := http.ListenAndServe(addr, server.NewHandler(shared.New())); err != nil {
		log.Fatal(err)
	}
}
