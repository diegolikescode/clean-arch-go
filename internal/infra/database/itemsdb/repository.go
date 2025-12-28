package itemsdb

import (
	"database/sql"
	"strings"

	"project/internal/domain/items"
	"project/pkg"
)

type ItemRepository struct {
	db  *sql.DB
	log *pkg.Logger
}

func (r *ItemRepository) mapSpecs(strSpecs string) map[string]string {
	specs := strings.Split(strSpecs, ";")

	specsMap := make(map[string]string)
	for _, spec := range specs {
		curr := strings.Split(spec, ":")
		if len(curr) != 2 {
			r.log.Warn("specs with bad format", "spec", spec)
			continue
		}
		specsMap[curr[0]] = curr[1]
	}
	return specsMap
}

func (r *ItemRepository) mapResults(rows *sql.Rows) ([]items.Item, error) {
	r.log.Info("mapping results")
	result := []items.Item{}
	for rows.Next() {
		var i items.Item
		var strSpecs string

		err := rows.Scan(&i.ID, &i.Name, &i.Description, &i.Price, &i.Rating, &i.ImgURL, &strSpecs)
		if err != nil {
			r.log.Error("error scanning row", "err", err)
			return nil, err
		}
		i.Specifications = r.mapSpecs(strSpecs)
		result = append(result, i)
	}

	return result, nil
}

func (r *ItemRepository) Find() ([]items.Item, error) {
	r.log.Error("start querying random list")
	rows, err := r.db.Query(SelectQuery)
	if err != nil {
		r.log.Error("error querying the database", "err", err)
		return nil, err
	}
	defer rows.Close()
	r.log.Info("rows queried successfully")

	result, err := r.mapResults(rows)
	if err != nil {
		r.log.Error("error mapping results", "err", err)
		return nil, err
	}
	r.log.Info("results mapped successfully")

	return result, nil
}

func (r *ItemRepository) FindWithIDs(ids []string) ([]items.Item, error) {
	r.log.Error("start querying with IDs", "ids", ids)

	query := buildFindByIDsQuery(ids)
	r.log.Info("query built successfully", "query", query)
	rows, err := r.db.Query(query)
	if err != nil {
		r.log.Error("error querying the database", "err", err)
		return nil, err
	}
	defer rows.Close()
	r.log.Info("rows queried successfully")

	result, err := r.mapResults(rows)
	if err != nil {
		r.log.Error("error mapping results", "err", err)
		return nil, err
	}
	r.log.Info("results mapped successfully")

	return result, nil
}

func NewItemRepository(db *sql.DB, log *pkg.Logger) *ItemRepository {
	return &ItemRepository{db: db, log: log}
}
