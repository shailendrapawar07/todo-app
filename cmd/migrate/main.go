package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	godotenv.Load()

	direction := "up"
	if len(os.Args) > 1 {
		direction = os.Args[1]
	}

	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := ensureMigrationsTable(db); err != nil {
		log.Fatal(err)
	}

	if direction == "up" {
		migrateUp(db)
	} else {
		migrateDown(db)
	}
}

func ensureMigrationsTable(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	return err
}

func migrateUp(db *sql.DB) {
	files, _ := filepath.Glob("migrations/*.up.sql")
	sort.Strings(files)

	for _, f := range files {
		version := migrationVersion(f)

		var exists bool
		db.QueryRow(`SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)`, version).Scan(&exists)
		if exists {
			fmt.Printf("skipping %s (already applied)\n", version)
			continue
		}

		content, _ := os.ReadFile(f)
		tx, _ := db.Begin()
		if _, err := tx.Exec(string(content)); err != nil {
			tx.Rollback()
			log.Fatalf("failed on %s: %v", f, err)
		}
		tx.Exec(`INSERT INTO schema_migrations (version) VALUES ($1)`, version)
		tx.Commit()
		fmt.Printf("✅ applied %s\n", version)
	}
}

func migrateDown(db *sql.DB) {
	var version string
	err := db.QueryRow(`SELECT version FROM schema_migrations ORDER BY applied_at DESC LIMIT 1`).Scan(&version)
	if err != nil {
		log.Fatal("nothing to roll back")
	}

	f := fmt.Sprintf("migrations/%s.down.sql", version)
	content, _ := os.ReadFile(f)
	tx, _ := db.Begin()
	if _, err := tx.Exec(string(content)); err != nil {
		tx.Rollback()
		log.Fatalf("rollback failed: %v", err)
	}
	tx.Exec(`DELETE FROM schema_migrations WHERE version=$1`, version)
	tx.Commit()
	fmt.Printf("✅ rolled back %s\n", version)
}

func migrationVersion(path string) string {
	base := filepath.Base(path)
	return strings.TrimSuffix(strings.TrimSuffix(base, ".up.sql"), ".down.sql")
}
