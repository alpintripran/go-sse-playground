package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/go-sse/handlers"
)

func main() {
	mux := http.NewServeMux()
	h := handlers.NewHandler(mux)

	h.Register()

	server := &http.Server{
		Addr: ":8080",
		Handler: mux,
	}

	fmt.Printf("server run at port %v", server.Addr)
	err := server.ListenAndServe()
	if err != nil {
		log.Fatalf("server error => %v", err.Error())
	}
}