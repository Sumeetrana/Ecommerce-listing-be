package main

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

type Storage interface {
	// CreateUser(*User) error
	// GetUserById(int) (*User, error)
	CreateProduct(*Product) error
	UpdateProduct(*Product) error
	DeleteProduct(int) error
	GetAllProducts() ([]*Product, error)
}

type PostgressStore struct {
	db *sql.DB
}

func NewPostgresStore() (*PostgressStore, error) {
	connStr := "user=postgres password=gobank port=5433 dbname=postgres sslmode=disable"
	db, err := sql.Open("postgres", connStr)

	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &PostgressStore{
		db: db,
	}, nil
}

func (s *PostgressStore) Init() error {
	if err := s.createProductTable(); err != nil {
		return err
	}

	if err := s.createUserTable(); err != nil {
		return err
	}

	return nil
}

func (s *PostgressStore) createProductTable() error {
	query := `CREATE TABLE IF NOT EXISTS Product (
		id serial primary key,
		name VARCHAR(50),
		quantity VARCHAR(50),
		image VARCHAR(100),
		price VARCHAR(50)
	)`

	_, err := s.db.Exec(query)
	return err
}

func (s *PostgressStore) createUserTable() error {
	query := `CREATE TABLE IF NOT EXISTS "User" (
		id serial primary key,
		first_name VARCHAR(50),
		last_name VARCHAR(50),
		email VARCHAR(50),
		password VARCHAR(50)
	)`

	_, err := s.db.Exec(query)
	return err
}

func (s *PostgressStore) CreateProduct(product *Product) error {
	query := `INSERT INTO Product (name, quantity, image, price) values ($1, $2, $3, $4)`
	fmt.Println(product.Name, product.Quantity, product.Image, product.Price)
	resp, err := s.db.Exec(query, product.Name, product.Quantity, product.Image, product.Price)

	if err != nil {
		fmt.Println(err)
		return err
	}

	fmt.Printf("%+v\n", resp)

	return nil
}

func (s *PostgressStore) GetAllProducts() ([]*Product, error) {
	query := `SELECT * FROM Product`
	rows, err := s.db.Query(query)

	if err != nil {
		return nil, err
	}

	products := []*Product{}

	for rows.Next() {
		product, err := scanIntoAccount(rows)
		if err != nil {
			return nil, err
		}

		products = append(products, product)
	}

	return products, nil
}

func (s *PostgressStore) DeleteProduct(id int) error {
	_, err := s.db.Exec("DELETE FROM Product WHERE ID = $1", id)

	if err != nil {
		return err
	}

	return nil
}

func (s *PostgressStore) UpdateProduct(product *Product) error {
	query := `UPDATE Product SET name = $1, quantity = $2, image = $3, price = $4 WHERE id = $5`
	_, err := s.db.Exec(query, product.Name, product.Quantity, product.Image, product.Price, product.ID)

	if err != nil {
		return err
	}

	return nil
}

func scanIntoAccount(rows *sql.Rows) (*Product, error) {
	product := new(Product)

	err := rows.Scan(&product.ID, &product.Name, &product.Quantity, &product.Image, &product.Price)

	if err != nil {
		return nil, err
	}

	return product, nil
}
