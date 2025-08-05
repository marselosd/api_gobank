package db

import (
	"database/sql"
	"log"
	"os"
	"testing"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

const (
	dbDriver = "postgres"
)

var testQueries *Queries
var testDB *sql.DB

func TestMain(m *testing.M) {
	var err error

	// Loading DB_URL for dbSource
	err = godotenv.Load("../../.env")
	if err != nil {
		log.Fatalf("Error loading .env file: %v.", err)
	}

	dbSource := os.Getenv("DB_URL")
	if dbSource == "" {
		log.Fatalf("DB_URL not set.")
	}

	// Main Test
	testDB, err = sql.Open(dbDriver, dbSource)
	if err != nil {
		log.Fatalf("Cannot connect to db: %v", err)
	}

	testQueries = New(testDB)

	os.Exit(m.Run())
}
