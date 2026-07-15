package main

import (
	"log"

	"em-server/database"
	"em-server/routes"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	database.Init()
	r := routes.SetupRouter()
	r.Run(":8080")
}
