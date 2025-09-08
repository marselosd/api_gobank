package db

import (
	"GoBank/db/util"
	"database/sql"
	"log"
	"os"
	"testing"

	_ "github.com/lib/pq"
)

var testQueries *Queries
var testDB *sql.DB

func TestMain(m *testing.M) {
	// Loading DB_URL for dbSource
	config, err := util.Load("../..")
	if err != nil {
		log.Fatal("Fatal. Couldn't load config:", err)
	}

	// Main Test
	testDB, err = sql.Open(config.DBDriver, config.DBUrl)
	if err != nil {
		log.Fatalf("Cannot connect to db: %v", err)
	}

	testQueries = New(testDB)

	os.Exit(m.Run())
}
