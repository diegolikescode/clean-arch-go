package itemsdb

import (
	"fmt"
	"strings"
)

// id INTEGER PRIMARY KEY AUTOINCREMENT,
// name TEXT NOT NULL,
// description TEXT,
// price REAL,
// rating REAL,
// image_url TEXT,
// specifications TEXT
const (
	SelectQuery = `SELECT id, name, description, price, rating, image_url, specifications
		FROM items
		WHERE id >= (
			SELECT ABS(RANDOM()) % (SELECT MAX(id) FROM items)
		)
		LIMIT 50;`
)

func buildFindByIDsQuery(ids []string) string {
	query := fmt.Sprintf(`
		SELECT id, name, description, price, rating, image_url
		FROM items
		WHERE id IN (%s)
	`, strings.Join(ids, ","))

	return query
}
