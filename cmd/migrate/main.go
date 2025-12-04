package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"logical-replication/internal/db"
)

func main() {
	log.SetOutput(os.Stdout)
	log.SetFlags(log.Ltime | log.Lmsgprefix)

	log.Println("Running migrations...")

	legacy, err := db.ConnectWithRetry(db.LegacyConnStr, "legacy")
	if err != nil {
		log.Fatalf("Failed to connect to legacy: %v", err)
	}
	defer legacy.Close()

	harmony, err := db.ConnectWithRetry(db.HarmonyConnStr, "harmony")
	if err != nil {
		log.Fatalf("Failed to connect to harmony: %v", err)
	}
	defer harmony.Close()

	log.Println("Migrating legacy...")
	if err := runMigrations(legacy); err != nil {
		log.Fatalf("Failed: %v", err)
	}

	log.Println("Migrating harmony...")
	if err := runMigrations(harmony); err != nil {
		log.Fatalf("Failed: %v", err)
	}

	log.Println("Done")
}

func runMigrations(database *sql.DB) error {
	migrations := []struct {
		name string
		sql  string
	}{
		{
			name: "Create users table",
			sql: `
				CREATE TABLE IF NOT EXISTS users (
					id SERIAL PRIMARY KEY,
					name VARCHAR(100) NOT NULL,
					email VARCHAR(255) UNIQUE NOT NULL,
					created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
				);
			`,
		},
	}

	for _, m := range migrations {
		if _, err := database.Exec(m.sql); err != nil {
			return fmt.Errorf("migration '%s' failed: %v", m.name, err)
		}
		log.Printf("  ✓ %s", m.name)
	}

	return nil
}
