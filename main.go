package main

import (
	"flag"
	"log"

	"github.com/tomkmangattu/myredis/src/server"
)

func main() {
	addr := flag.String("addr", ":6378", "address to listen on")
	flag.Parse()

	server := server.New(*addr)
	if err := server.Start(); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
