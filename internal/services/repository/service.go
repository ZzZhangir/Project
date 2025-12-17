package repository

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/zzzhangir/project/internal/domain/models"
)

type service struct {
	configs Configs
	db      *sql.DB
}

func (s *service) Init() error {
	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		s.configs.Host,
		s.configs.Port,
		s.configs.Login,
		s.configs.Password,
		s.configs.DbName)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		return fmt.Errorf("failed to open db connection: %w", err)
	}

	err = db.Ping()
	if err != nil {
		return err
	}

	log.Println("Successfully connected to database")

	s.db = db

	if err := s.createTables(); err != nil {
		return fmt.Errorf("failed to create tables: %w", err)
	}

	return nil
}

func (s *service) createTables() error {
	_, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS users (
		id UUID PRIMARY KEY,
		username VARCHAR(255) NOT NULL UNIQUE,
		password VARCHAR(255) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		return fmt.Errorf("failed to create users table: %w", err)
	}

	_, err = s.db.Exec(`CREATE TABLE IF NOT EXISTS products (
		id UUID PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		price NUMERIC(10,2) NOT NULL,
		quantity INTEGER NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		return fmt.Errorf("failed to create products table: %w", err)
	}

	_, err = s.db.Exec(`CREATE TABLE IF NOT EXISTS purchases (
		id UUID PRIMARY KEY,
		status VARCHAR(255) NOT NULL DEFAULT 'completed',
		user_id UUID REFERENCES users(id),
		product_id UUID REFERENCES products(id),
		quantity INTEGER NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		return fmt.Errorf("failed to create purchase table: %w", err)
	}

	log.Println("Tables initialized successfully")
	return nil
}

func NewService(configs Configs) (Service, error) {
	s := &service{
		configs: configs,
	}

	if err := s.Init(); err != nil {
		return nil, fmt.Errorf("failed to initialize service: %w", err)
	}

	return s, nil
}

func (s *service) CreateUser(user *models.User) error {
	user.ID = uuid.New().String()
	log.Printf("Creating user: %v\n", user)

	err := s.db.QueryRow(`
		INSERT INTO users (id, username, password)
		VALUES ($1, $2, $3)
		RETURNING created_at
	`, user.ID, user.Username, user.Password).Scan(&user.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to insert user: %w", err)
	}
	return nil
}

func (s *service) UpdateUser(user *models.User) error {
	log.Printf("Updating user: %v\n", user)

	err := s.db.QueryRow(`
		UPDATE users SET username = $1, password = $2 
		WHERE id = $3 
		RETURNING created_at
	`, user.Username, user.Password, user.ID).Scan(&user.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}
	return nil
}

func (s *service) DeleteUser(id string) error {
	log.Printf("Deleting user ID: %s\n", id)

	_, err := s.db.Exec(`DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

func (s *service) ListUsers() ([]*models.User, error) {
	rows, err := s.db.Query(`SELECT id, username, password, created_at FROM users`)
	if err != nil {
		return nil, fmt.Errorf("failed to query users: %w", err)
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Username, &user.Password, &user.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, &user)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return users, nil
}

func (s *service) GetUserByID(id string) (*models.User, error) {
	var user models.User

	err := s.db.QueryRow(`
		SELECT id, username, password, created_at 
		FROM users 
		WHERE id = $1
	`, id).Scan(&user.ID, &user.Username, &user.Password, &user.CreatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return &user, nil
}

func (s *service) ListUsersSort(sort, order string, limit, offset int) ([]*models.User, error) {
	if sort == "" {
		sort = "created_at"
	}
	if order != "asc" && order != "desc" {
		order = "asc"
	}
	if limit <= 0 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	query := fmt.Sprintf(`
		SELECT id, username, password, created_at 
		FROM users 
		ORDER BY %s %s 
		LIMIT $1 OFFSET $2
	`, sort, order)

	rows, err := s.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query sorted users: %w", err)
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Username, &user.Password, &user.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, &user)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return users, nil
}

func (s *service) AddProduct(product *models.Product) error {
	product.ProductID = uuid.New().String()
	log.Printf("Adding product: %v\n", product)

	err := s.db.QueryRow(`
		INSERT INTO products (id, name, price, quantity)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at
	`, product.ProductID, product.ProductName, product.Price, product.Quantity).Scan(&product.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to insert product: %w", err)
	}
	return nil
}

func (s *service) UpdateProduct(product *models.Product) error {
	log.Printf("Updating product: %v\n", product)

	_, err := s.db.Exec(`
		UPDATE products 
		SET name = $1, price = $2, quantity = $3 
		WHERE id = $4
	`, product.ProductName, product.Price, product.Quantity, product.ProductID)

	if err != nil {
		return fmt.Errorf("failed to update product: %w", err)
	}
	return nil
}

func (s *service) DeleteProduct(id string) error {
	log.Printf("Deleting product ID: %s\n", id)

	_, err := s.db.Exec(`DELETE FROM products WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}
	return nil
}

func (s *service) ListProducts() ([]*models.Product, error) {
	rows, err := s.db.Query(`SELECT id, name, price, quantity, created_at FROM products`)
	if err != nil {
		return nil, fmt.Errorf("failed to query products: %w", err)
	}
	defer rows.Close()

	var products []*models.Product
	for rows.Next() {
		var product models.Product
		if err := rows.Scan(&product.ProductID, &product.ProductName, &product.Price,
			&product.Quantity, &product.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}
		products = append(products, &product)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return products, nil
}

func (s *service) GetProductByID(id string) (*models.Product, error) {
	var product models.Product

	err := s.db.QueryRow(`
		SELECT id, name, price, quantity, created_at 
		FROM products 
		WHERE id = $1
	`, id).Scan(&product.ProductID, &product.ProductName,
		&product.Price, &product.Quantity, &product.CreatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	return &product, nil
}

func (s *service) ListProductsSort(sort, order string, limit, offset int) ([]*models.Product, error) {
	if sort == "" {
		sort = "price"
	}
	if order != "asc" && order != "desc" {
		order = "asc"
	}
	if limit <= 0 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	query := fmt.Sprintf(`
		SELECT id, name, price, quantity, created_at 
		FROM products 
		ORDER BY %s %s 
		LIMIT $1 OFFSET $2
	`, sort, order)

	rows, err := s.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query sorted products: %w", err)
	}
	defer rows.Close()

	var products []*models.Product
	for rows.Next() {
		var product models.Product
		if err := rows.Scan(&product.ProductID, &product.ProductName,
			&product.Price, &product.Quantity, &product.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}
		products = append(products, &product)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %w", err)
	}

	return products, nil
}

func (s *service) ProcessPurchase(userID, productID string, quantity int) error {
	log.Printf("Processing purchase: UserID=%s, ProductID=%s, Quantity=%d", userID, productID, quantity)

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	var userExists bool
	err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`, userID).Scan(&userExists)
	if err != nil {
		return fmt.Errorf("failed to check user existence: %w", err)
	}
	if !userExists {
		return fmt.Errorf("user not found")
	}

	var availableQty int
	err = tx.QueryRow(`SELECT quantity FROM products WHERE id = $1`, productID).Scan(&availableQty)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("product not found")
		}
		return fmt.Errorf("failed to get product quantity: %w", err)
	}

	if availableQty < quantity {
		return fmt.Errorf("insufficient quantity: available %d, requested %d", availableQty, quantity)
	}

	purchaseID := uuid.New().String()
	_, err = tx.Exec(`
		INSERT INTO purchases (id, status, user_id, product_id, quantity, created_at)
		VALUES ($1, $2, $3, $4, $5, CURRENT_TIMESTAMP)`,
		purchaseID, "completed", userID, productID, quantity)
	if err != nil {
		return fmt.Errorf("failed to insert purchase: %w", err)
	}

	_, err = tx.Exec(`UPDATE products SET quantity = quantity - $1 WHERE id = $2`, quantity, productID)
	if err != nil {
		return fmt.Errorf("failed to update product quantity: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	log.Printf("Purchase completed successfully: PurchaseID=%s", purchaseID)
	return nil
}

func (s *service) UpdatePurchase(purchase *models.Purchase) error {
	log.Printf("Updating purchase status: %v\n", purchase)

	err := s.db.QueryRow(`
		UPDATE purchases SET status = $1 
		WHERE id = $2 
		RETURNING created_at
	`, purchase.Status, purchase.ID).Scan(&purchase.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to update purchase: %w", err)
	}
	return nil
}


