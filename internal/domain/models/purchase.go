package models

type Purchase struct {
	ID        string `json:"id" db:"id"`
	Status    string `json:"status" db:"status"`
	UserID    string `json:"user_id" db:"user_id"`
	ProductID string `json:"product_id" db:"product_id"`
	Quantity  int    `json:"quantity" db:"quantity"`
	CreatedAt string `json:"created_at" db:"created_at"`
}
