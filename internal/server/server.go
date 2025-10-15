package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
	"github.com/go-chi/chi/v5"
)

type ServerSt struct {
	Logger *log.Logger
	HTTP   *http.Server
}

func NewServer(logger *log.Logger) *ServerSt {
	r := chi.NewRouter()
	r.Get("/", handlers.GetHtml)
	r.Post("/upload", handlers.GetTranslateHtml)

	s := ServerSt{
		Logger: logger,
		HTTP: &http.Server{
			Addr:         ":8080",
			Handler:      r,
			ErrorLog:     logger,
			WriteTimeout: 10 * time.Second,
			ReadTimeout:  5 * time.Second,
			IdleTimeout:  15 * time.Second,
		},
	}

	return &s
}
