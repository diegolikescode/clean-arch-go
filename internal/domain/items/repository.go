package items

type Repository interface {
	Find(page int) ([]Item, error)
	FindWithIDs(ids []string) ([]Item, error)
}
