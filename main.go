package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	port := os.Getenv("PORT")

	// create new server multiplexer
	serverMux := http.NewServeMux()

	// create new server
	address := fmt.Sprintf(":%s", port)
	server := http.Server {
		Addr: address,
		Handler: serverMux,
	}
	
	fmt.Printf("Serving on: http://localhost:%s\n", port)

	// create handler intergface and register it with handler
	handler := http.FileServer(http.Dir("."))
	serverMux.Handle("/", handler)	// server index.html
	serverMux.HandleFunc("GET /api/healthz", HandleHealthz)

	// start server
	err := server.ListenAndServe()
	if err != nil {
		fmt.Println("error listening and server")
		return
	}
}