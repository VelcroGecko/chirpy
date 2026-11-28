package main

import (
	"fmt"
	"log"
	"net/http"
)

type apiHandler struct{}

func (apiHandler) ServeHTTP(http.ResponseWriter, *http.Request) {}

func main() {

	mux := http.NewServeMux() // so this is essentially a router

	mux.Handle("/api/", apiHandler{}) // adds a route at /api/

	mux.Handle("/app/", http.StripPrefix("/app/", http.FileServer(http.Dir("."))))

	healthz := func(w http.ResponseWriter, _ *http.Request) {
		//content type
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	}

	mux.HandleFunc("/healthz", healthz) // make health endpoint here

	server := &http.Server{ //builds the server
		Addr:    ":8080",
		Handler: mux,
	}
	fmt.Println("Starting server...")
	log.Fatal(server.ListenAndServe()) // starts server and blocks whilke server is running
}
