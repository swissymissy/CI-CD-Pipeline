package main
import (
	"fmt"
	"net/http"
)

func main() {
	// create new server multiplexer
	serverMux := http.NewServeMux()

	// create new server
	server := http.Server {
		Addr: ":8080",
		Handler: serverMux,
	}
	
	fmt.Printf("Serving on: http://localhost:8080\n")

	// create handler intergface and register it with handler
	handler := http.FileServer(http.Dir("."))
	serverMux.Handle("/", handler)	// server index.html

	// start server
	err := server.ListenAndServe()
	if err != nil {
		fmt.Println("error listening and server")
		return
	}
}