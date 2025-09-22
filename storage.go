package main

import (
	"database/sql"

	_ "github.com/lib/pq"
)

type Storage interface {
	CreateUser(*User) error
	GetUserById(int) (*User, error)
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
