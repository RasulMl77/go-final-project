package server

import (
	"net/http"
	"os"

	"github.com/RasulMl77/finalproject/pkg/api"
)

const defaultPort = "7540"

func Run() error {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = defaultPort
	}

	// Регистрируем API-обработчики
	api.Init()

	// Раздаём директорию web/
	fs := http.FileServer(http.Dir("web"))
	http.Handle("/", fs)

	return http.ListenAndServe(":"+port, nil)
}
