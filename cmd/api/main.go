package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cars-factory/internal/handler"
	"cars-factory/internal/service"
	"cars-factory/internal/store"
)

func main() {
	memStore, err := store.NewMemoryStore("data/models.json", "data/centers.json", "data/sales.json")
	if err != nil {
		log.Fatalf("Error inicializando store: %v", err)
	}

	svc := service.NewService(memStore)
	h := handler.NewHandler(svc)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", port),
		Handler: h,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("Servidor iniciado en %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Error en el servidor: %v", err)
		}
	}()

	sig := <-quit
	log.Printf("Señal recibida: %v. Iniciando shutdown...", sig)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Error en shutdown: %v", err)
	}

	log.Println("Servidor detenido correctamente")
}
