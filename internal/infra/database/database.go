/*
Package database
*/
package database

import (
	"database/sql"
	"log"
	"os"
	"sync"

	"project/internal/infra/config"

	_ "github.com/mattn/go-sqlite3"
)

var (
	db   *sql.DB
	once sync.Once
)

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func NewSQLiteConnection(cfg *config.Config) *sql.DB {
	once.Do(func() {
		var err error
		dbPath := cfg.Database.Name

		dbExists := fileExists(dbPath)

		db, err = sql.Open("sqlite3", dbPath)
		if err != nil {
			log.Fatalf("failed to open sqlite db: %v", err)
		}

		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)

		if !dbExists {
			log.Printf("database not found. Initializing schema and loading data from %s", cfg.Database.SeedCSVPath)
			if err := runSchema(db, cfg.Database.SchemaPath); err != nil {
				log.Fatalf("failed to init schema: %v", err)
			}

			if err := loadCSVData(db, cfg.Database.SeedCSVPath); err != nil {
				log.Fatalf("failed to seed database: %v", err)
			}
		}
	})

	return db
}
