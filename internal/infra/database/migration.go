package database

import (
	"database/sql"
	"encoding/csv"
	"io"
	"os"
)

func runSchema(db *sql.DB, path string) error {
	schema, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	_, err = db.Exec(string(schema))
	return err
}

func loadCSVData(db *sql.DB, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	_, err = reader.Read() // NOTE: skips the header
	if err != nil {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare(`
		INSERT INTO items (name, description, price, rating, image_url, specifications)
		VALUES (?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	// using Read() > ReadAll() ensure that we're not loading the whole CSV into memory
	for {
		row, err := reader.Read()
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}

		_, err = stmt.Exec(
			row[0],
			row[1],
			row[2],
			row[3],
			row[4],
			row[5],
		)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}
