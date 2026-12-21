// Command server is the backend for the Persona 4 Arena Recomp project.
package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
)

func main() {
	var rooms []string // Will hold all of the rooms that have been publically registered.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("200	OK\n"))
	})

	mux.HandleFunc("GET /rooms", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte(strconv.Itoa(len(rooms)) + "\n"))
		for _, roomCode := range rooms {
			w.Write([]byte(roomCode + "\n"))
		}
	})

	addr := ":" + port
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
