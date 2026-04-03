package main

import (
	"log"

	"github.com/RasulMl77/finalproject/pkg/db"
	"github.com/RasulMl77/finalproject/pkg/server"
)

func main() {
	if err := db.Init("scheduler.db"); err != nil {
		log.Fatal(err)
	}

	if err := server.Run(); err != nil {
		log.Fatal(err)
	}
}
