package db

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

const (
	LegacyConnStr  = "host=localhost port=5432 user=postgres password=postgres dbname=legacy_db sslmode=disable"
	HarmonyConnStr = "host=localhost port=5433 user=postgres password=postgres dbname=harmony_db sslmode=disable"
)

func ConnectWithRetry(connStr, name string) (*sql.DB, error) {
	var db *sql.DB
	var err error

	for i := 0; i < 10; i++ {
		db, err = sql.Open("postgres", connStr)
		if err != nil {
			log.Printf("Attempt %d: Failed to open connection to %s: %v", i+1, name, err)
			time.Sleep(2 * time.Second)
			continue
		}

		err = db.Ping()
		if err == nil {
			log.Printf("✓ Connected to %s database", name)
			return db, nil
		}

		log.Printf("Attempt %d: Failed to ping %s: %v", i+1, name, err)
		time.Sleep(2 * time.Second)
	}

	return nil, fmt.Errorf("failed to connect to %s after retries: %v", name, err)
}

func ShowVersion(db *sql.DB, name string) {
	var version string
	if err := db.QueryRow("SELECT version()").Scan(&version); err != nil {
		log.Printf("  %s: (error getting version)", name)
		return
	}
	if len(version) > 60 {
		version = version[:60] + "..."
	}
	log.Printf("  %s: %s", name, version)
}
