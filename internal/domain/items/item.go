/*
Package items is where all the item's business logic reside
*/
package items

type Item struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	ImgURL         string            `json:"imgUrl"`
	Description    string            `json:"description"`
	Price          float32           `json:"price"`
	Rating         float32           `json:"rating"`
	Specifications map[string]string `json:"specifications"`
}

func NewItem(id, name, imgURL, description string, price float32, rating float32, specs map[string]string) *Item {
	return &Item{
		ID:             id,
		Name:           name,
		ImgURL:         imgURL,
		Description:    description,
		Price:          price,
		Rating:         rating,
		Specifications: specs,
	}
}
