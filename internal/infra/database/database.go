package database

import (
	"database/sql"
	"os"
	"sync"

	"project/internal/infra/config"
	"project/pkg"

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

func NewSQLiteConnection(cfg *config.Config, log *pkg.Logger) *sql.DB {
	// NOTE: this sync.Once makes sure this function is called only once, even if this happens to run more than once.
	once.Do(func() {
		var err error
		dbPath := cfg.Database.Name

		dbExists := fileExists(dbPath)

		db, err = sql.Open("sqlite3", dbPath)
		if err != nil {
			log.Error("failed to open sqlite db", "err", err)
			panic(err)
		}

		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)

		// NOTE: setup the seed.csv file if the database doesn't exist yet
		if !dbExists {
			log.Warn("database not found. Initializing schema and loading data from seed CSV", "seed_path", cfg.Database.SeedCSVPath)
			if err := runSchema(db, cfg.Database.SchemaPath); err != nil {
				log.Error("failed to init schema", "err", err)
				panic(err)
			}

			if err := loadCSVData(db, cfg.Database.SeedCSVPath); err != nil {
				log.Error("failed to seed database", "err", err)
				panic(err)
			}
		}
	})

	return db
}
