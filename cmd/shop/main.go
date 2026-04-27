package main

import "alifshop/internal/product"

func main() {
	phone := product.Product{
		ID:     7291,
		Name:   "Xiaomi Redmi Note 14 Pro",
		Price:  2499000,
		Months: 12,
	}
	product.PrintProduct(phone)
}
