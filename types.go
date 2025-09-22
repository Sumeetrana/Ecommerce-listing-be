package main

type Product struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Quantity string `json:"quantity"`
	Image    string `json:"image"`
	Price    string `json:"price"`
}

type User struct {
	ID        int    `json:"id"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

type CreateProductReq struct {
	Name     string `json:"name"`
	Quantity string `json:"quantity"`
	Image    string `json:"image"`
	Price    string `json:"price"`
}

type DeleteProductReq struct {
	ID int `json:"id"`
}

type UpdateProductReq struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Quantity string `json:"quantity"`
	Image    string `json:"image"`
	Price    string `json:"price"`
}

func NewProduct(name, quantity, image, price string) *Product {
	return &Product{
		Name:     name,
		Quantity: quantity,
		Image:    image,
		Price:    price,
	}
}

func UpdateProduct(id int, name, quantity, image, price string) *Product {
	return &Product{
		ID:       id,
		Name:     name,
		Quantity: quantity,
		Image:    image,
		Price:    price,
	}
}
