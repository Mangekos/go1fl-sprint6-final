package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime)
	srv := server.New(logger)
	if err := srv.NewServer.ListenAndServe(); err != nil {
		logger.Fatalf("failed to start server: %v", err)
	}
}
