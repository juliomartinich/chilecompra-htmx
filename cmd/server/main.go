package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"chilecompra-htmx/internal/chilecompra"
	"chilecompra-htmx/internal/web"
)

func main() {
	port := getenv("PORT", "8080")
	ticket := os.Getenv("CHILECOMPRA_TICKET")

	apiClient := chilecompra.NewClient(
		"https://api.mercadopublico.cl/servicios/v1/publico",
		ticket,
		&http.Client{Timeout: 20 * time.Second},
	)

	handler, err := web.NewHandler(apiClient, "templates")
	if err != nil {
		log.Fatalf("inicializando aplicación: %v", err)
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Servidor disponible en http://localhost:%s", port)
	if ticket == "" {
		log.Printf("ADVERTENCIA: falta CHILECOMPRA_TICKET; la interfaz funcionará, pero las consultas serán rechazadas")
	}

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("servidor: %v", err)
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
