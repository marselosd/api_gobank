package main

import (
	"GoBank/api"
	db "GoBank/db/sqlc"
	"GoBank/db/util"
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

func main() {
	config, err := util.Load(".")
	if err != nil {
		log.Fatal("Fatal. Couldn't load config:", err)
	}

	connection, err := sql.Open(config.DBDriver, config.DBUrl)
	if err != nil {
		log.Fatal("Fatal. Couldn't connect to db:", err)
	}

	store := db.NewStore(connection)
	server := api.New(store)

	err = server.Start(config.ServerAddress)
	if err != nil {
		log.Fatal("Fatal. Couldn't start server:", err)
	}
}
