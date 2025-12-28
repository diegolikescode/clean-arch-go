package itemsdb

import (
	"fmt"
	"strings"
)

/*
NOTE: a completely RANDOM list of items,
we could page these by doing "WHERE id > ?" and using "LIMIT 30" (the IDs are sequential)
but again, random looks better
*/
const (
	SelectQuery = `SELECT id, name, description, price, rating, image_url, specifications
		FROM items
		ORDER BY RANDOM()
		LIMIT 30;`
)

func buildFindByIDsQuery(ids []string) string {
	query := fmt.Sprintf(`
		SELECT id, name, description, price, rating, image_url, specifications
		FROM items
		WHERE id IN (%s)
	`, strings.Join(ids, ","))

	return query
}
