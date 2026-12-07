package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"flight-searcher/nuitee"
	"flight-searcher/server"
	"flight-searcher/web"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	flag.Parse()

	apiKey := os.Getenv("NUITEE_API_KEY")
	if apiKey == "" {
		apiKey = os.Getenv("SANDBOX_API_KEY")
	}
	if apiKey == "" {
		log.Fatal("set NUITEE_API_KEY or SANDBOX_API_KEY in the environment")
	}

	client, err := nuitee.NewClient(apiKey)
	if err != nil {
		log.Fatal(err)
	}

	handler := server.NewHandler(client, web.Assets)
	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	fmt.Printf("Flight Searcher running at http://localhost%s\n", *addr)
	log.Fatal(srv.ListenAndServe())
}
