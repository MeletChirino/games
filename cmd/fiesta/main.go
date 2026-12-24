package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	yonuncanunca "fiestajuego/games/yo-nunca-nunca"
)

func main() {
	addr := flag.String("addr", ":8080", "dirección HTTP (usa :8080 para acceso desde la red local)")
	flag.Parse()

	handler, err := yonuncanunca.NewHandler()
	if err != nil {
		log.Fatalf("cargar Yo nunca nunca: %v", err)
	}

	server := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Yo nunca nunca disponible en http://%s", *addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
