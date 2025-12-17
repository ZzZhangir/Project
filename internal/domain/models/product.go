package models

type Product struct {
	ProductID   string  `json:"id" db:"id"`
	ProductName string  `json:"name" db:"name"`
	Price       float64 `json:"price" db:"price"`
	Quantity    int     `json:"quantity" db:"quantity"`
	CreatedAt   string  `json:"created_at" db:"created_at"`
}
