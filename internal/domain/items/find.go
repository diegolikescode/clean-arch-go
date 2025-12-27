package items

type FindItems struct {
	repository Repository
}

func (f *FindItems) FindWithIDs(ids []string) ([]Item, error) {
	items, err := f.repository.FindWithIDs(ids)
	if err != nil {
		return nil, err
	}

	return items, nil
}

func (f *FindItems) Find(page int) ([]Item, error) {
	items, err := f.repository.Find(page)
	if err != nil {
		return nil, err
	}

	return items, nil
}

func NewFindItems(repo Repository) *FindItems {
	return &FindItems{repository: repo}
}
