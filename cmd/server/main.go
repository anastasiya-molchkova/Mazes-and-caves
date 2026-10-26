// Command server runs the Maze web interface and its HTTP API.
package main

import (
	"flag"
	"log"
	"net/http"

	"maze/internal/api"
	"maze/internal/webui"
)

func main() {
	addr := flag.String("addr", "localhost:8080", "address to listen on")
	flag.Parse()

	mux := http.NewServeMux()
	mux.Handle("/api/", api.NewHandler())
	mux.Handle("/", webui.Handler())

	log.Printf("Maze web interface: http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
