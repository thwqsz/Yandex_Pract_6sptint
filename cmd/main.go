package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime)
	srv := server.NewServer(logger)

	logger.Println("Сервер запускается на :8080...")
	if err := srv.HTTP.ListenAndServe(); err != nil {
		logger.Fatal("Ошибка запуска:", err)
	}
}
