package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"gittea.dev/lorenz-xyz/slide/server"
	"gittea.dev/lorenz-xyz/slide/shared"
)

func main() {
	addr := os.Getenv("GAME_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	engine := shared.New()
	go func() {
		ticker := time.NewTicker(time.Second / 60)
		defer ticker.Stop()
		for range ticker.C {
			engine.Step(1.0 / 60)
		}
	}()
	log.Printf("game server listening on %s", addr)
	if err := http.ListenAndServe(addr, server.NewHandler(engine)); err != nil {
		log.Fatal(err)
	}
}
