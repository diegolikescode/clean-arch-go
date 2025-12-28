package items

type Repository interface {
	Find() ([]Item, error)
	FindWithIDs(ids []string) ([]Item, error)
}
