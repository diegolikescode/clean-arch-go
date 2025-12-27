package database

import (
	"database/sql"
	"encoding/csv"
	"fmt"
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
	records, err := reader.ReadAll() // TODO: switch to read single record
	if err != nil {
		return err
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare(`
		INSERT INTO items (name, description, price, rating, image_url, specifications)
		VALUES (?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, row := range records[:1] {
		fmt.Println("my row", row)
		// if i == 0 {
		// 	continue // skip header
		// }

		_, err := stmt.Exec(
			row[0],
			row[1],
			row[2],
			row[3],
			row[4],
		)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}
