package items

import "project/pkg"

type FindItems struct {
	repository Repository
	log        *pkg.Logger
}

func (f *FindItems) FindWithIDs(ids []string) ([]Item, error) {
	f.log.Info("searching for ids", "ids", ids)
	items, err := f.repository.FindWithIDs(ids)
	if err != nil {
		f.log.Error("error while searching for ids", "err", err)
		return nil, err
	}

	return items, nil
}

func (f *FindItems) Find() ([]Item, error) {
	f.log.Info("getting random items")
	items, err := f.repository.Find()
	if err != nil {
		f.log.Error("error while getting random items", "err", err)
		return nil, err
	}
	f.log.Info("random items queried successfully", "items_length", len(items))

	return items, nil
}

func NewFindItems(repo Repository, log *pkg.Logger) *FindItems {
	return &FindItems{repository: repo, log: log}
}
