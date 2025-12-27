package itemsdb

import (
	"database/sql"
	"strings"

	"project/internal/domain/items"

	"github.com/gofiber/fiber/v3/log"
)

type ItemRepository struct {
	db *sql.DB
}

func (r *ItemRepository) mapSpecs(strSpecs string) map[string]string {
	specs := strings.Split(strSpecs, ";")

	specsMap := make(map[string]string)
	for _, spec := range specs {
		curr := strings.Split(spec, ":")
		specsMap[curr[0]] = curr[1]
	}
	return specsMap
}

func (r *ItemRepository) mapResults(rows *sql.Rows) ([]items.Item, error) {
	result := []items.Item{}
	for rows.Next() {
		var i items.Item
		var strSpecs string

		err := rows.Scan(i.ID, &i.Name, &i.Description, &i.Price, &i.Rating, &i.ImgURL, &strSpecs)
		if err != nil {
			log.Errorf("error scanning row: %v", err)
			return nil, err
		}
		i.Specifications = r.mapSpecs(strSpecs)
		result = append(result, i)
	}

	return result, nil
}

// TODO: pagination
func (r *ItemRepository) Find(page int) ([]items.Item, error) {
	rows, err := r.db.Query(SELECT_QUERY)
	if err != nil {
		log.Errorf("error querying the database: %v", err)
		return nil, err
	}
	defer rows.Close()

	result, err := r.mapResults(rows)
	if err != nil {
		log.Errorf("error mapping results: %v", err)
		return nil, err
	}

	return result, nil
}

func (r *ItemRepository) FindWithIDs(ids []string) ([]items.Item, error) {
	return nil, nil
}

func NewItemRepository(db *sql.DB) *ItemRepository {
	return &ItemRepository{db: db}
}
