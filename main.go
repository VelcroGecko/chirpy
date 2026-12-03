package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) handlerCount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(200)
	message := fmt.Sprintf(`
		<html>
  			<body>
    			<h1>Welcome, Chirpy Admin</h1>
    			<p>Chirpy has been visited %d times!</p>
  			</body>
		</html>`, cfg.fileserverHits.Load())
	w.Write([]byte(message))
}

func (cfg *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {
	cfg.fileserverHits.Store(0)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(200)
	fmt.Fprintf(w, "reset count to zero")
}

type apiHandler struct{}

func (apiHandler) ServeHTTP(http.ResponseWriter, *http.Request) {}

func main() {

	//setup
	apiCfg := apiConfig{}

	mux := http.NewServeMux() // so this is essentially a router

	// Handlers
	mux.Handle("/app/", http.StripPrefix("/app/", apiCfg.middlewareMetricsInc(http.FileServer(http.Dir(".")))))

	healthz := func(w http.ResponseWriter, _ *http.Request) {
		//content type
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(200)
		w.Write([]byte("OK"))
	}
	mux.HandleFunc("GET /api/healthz", healthz)               // make health endpoint here
	mux.HandleFunc("GET /admin/metrics", apiCfg.handlerCount) // make metrics endpoint here
	mux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)  // make metrics reset endpoint here

	// build and start server
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
	fmt.Println("Starting server...")
	log.Fatal(server.ListenAndServe()) // starts server and blocks while server is running
}
