package repository

import "github.com/zzzhangir/project/internal/domain/models"

type Service interface {
	Init() error
	GetUserByID(id string) (*models.User, error)
	CreateUser(user *models.User) error
	UpdateUser(user *models.User) error
	DeleteUser(id string) error
	ListUsers() ([]*models.User, error)
	ListUsersSort(sort, order string, limit, offset int) ([]*models.User, error)

	AddProduct(product *models.Product) error
	UpdateProduct(product *models.Product) error
	DeleteProduct(id string) error
	ListProducts() ([]*models.Product, error)
	GetProductByID(id string) (*models.Product, error)
	ListProductsSort(sort, order string, limit, offset int) ([]*models.Product, error)

	ProcessPurchase(userID, productID string, quantity int) error
	UpdatePurchase(purchase *models.Purchase) error
}
