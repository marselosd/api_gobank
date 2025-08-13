package main

import (
	"GoBank/api"
	db "GoBank/db/sqlc"
	"database/sql"
	"github.com/joho/godotenv"
	"log"
	"os"

	_ "github.com/lib/pq"
)

const dbDriver = "postgres"
const serverAddress = "0.0.0.0:8080"

func main() {
	err := godotenv.Load("./.env")
	if err != nil {
		log.Fatalf("Error loading .env file: %v.", err)
	}

	dbSource := os.Getenv("DB_URL")
	if dbSource == "" {
		log.Fatalf("DB_URL not set.")
	}

	connection, err := sql.Open(dbDriver, dbSource)
	if err != nil {
		log.Fatal("Fatal. Couldn't connect to db:", err)
	}

	store := db.NewStore(connection)
	server := api.New(store)

	err = server.Start(serverAddress)
	if err != nil {
		log.Fatal("Fatal. Couldn't start server:", err)
	}
}
