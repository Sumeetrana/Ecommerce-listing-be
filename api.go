package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

type APIServer struct {
	listenAddr string
	store      Storage
}

func NewAPIServer(listerAddr string, store Storage) *APIServer {
	return &APIServer{
		listenAddr: listerAddr,
		store:      store,
	}
}

func (s *APIServer) Run() {
	router := mux.NewRouter()

	router.HandleFunc("/products", makeHTTPHandlerFunc(s.handleProduct))
	// router.HandleFunc("/users", s.handleUser)

	http.ListenAndServe(s.listenAddr, router)
}

func (s *APIServer) handleProduct(w http.ResponseWriter, r *http.Request) error {
	if r.Method == "GET" {
		s.handleGetAllProducts(w, r)
	}

	if r.Method == "POST" {
		s.handleCreateProduct(w, r)
	}

	if r.Method == "DELETE" {
		s.handleDeleteProduct(w, r)
	}

	if r.Method == "PATCH" {
		s.handleUpdateProduct(w, r)
	}

	return fmt.Errorf("method not allowed %s", r.Method)
}

func (s *APIServer) handleGetAllProducts(w http.ResponseWriter, _ *http.Request) error {
	products, err := s.store.GetAllProducts()

	if err != nil {
		return err
	}

	return WriteJSON(w, http.StatusOK, products)
}

func (s *APIServer) handleCreateProduct(w http.ResponseWriter, r *http.Request) error {
	createProductReq := CreateProductReq{}

	if err := json.NewDecoder(r.Body).Decode(&createProductReq); err != nil {
		return err
	}

	newProduct := NewProduct(createProductReq.Name, createProductReq.Quantity, createProductReq.Image, createProductReq.Price)

	err := s.store.CreateProduct(newProduct)

	if err != nil {
		return err
	}

	return WriteJSON(w, http.StatusCreated, newProduct)
}

func (s *APIServer) handleDeleteProduct(w http.ResponseWriter, r *http.Request) error {
	deleteProductReq := DeleteProductReq{}

	if err := json.NewDecoder(r.Body).Decode(&deleteProductReq); err != nil {
		return err
	}

	err := s.store.DeleteProduct(deleteProductReq.ID)

	if err != nil {
		return err
	}

	return WriteJSON(w, http.StatusOK, deleteProductReq)
}

func (s *APIServer) handleUpdateProduct(w http.ResponseWriter, r *http.Request) error {
	updateProductReq := UpdateProductReq{}

	if err := json.NewDecoder(r.Body).Decode(&updateProductReq); err != nil {
		return err
	}

	updatedProduct := UpdateProduct(updateProductReq.ID, updateProductReq.Name, updateProductReq.Quantity, updateProductReq.Image, updateProductReq.Price)

	err := s.store.UpdateProduct(updatedProduct)

	if err != nil {
		return err
	}

	return WriteJSON(w, http.StatusOK, updateProductReq)

}

func WriteJSON(w http.ResponseWriter, status int, v any) error {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(status)

	return json.NewEncoder(w).Encode(v)
}

type ApiError struct {
	Error string
}

type apiFunc func(http.ResponseWriter, *http.Request) error

func makeHTTPHandlerFunc(f apiFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := f(w, r); err != nil {
			WriteJSON(w, http.StatusBadRequest, ApiError{Error: err.Error()})
		}
	}
}
