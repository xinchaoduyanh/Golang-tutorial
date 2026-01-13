package models

import "fmt"

// Product represents a product in inventory
type Product struct {
	ID    int
	Name  string
	Price float64
	Stock int
}

// String returns string representation of Product
func (p *Product) String() string {
	return fmt.Sprintf("%s - $%.2f (%d in stock)", p.Name, p.Price, p.Stock)
}

// IsAvailable checks if product is in stock
func (p *Product) IsAvailable() bool {
	return p.Stock > 0
}

// ReduceStock reduces stock by quantity
func (p *Product) ReduceStock(quantity int) error {
	if quantity > p.Stock {
		return fmt.Errorf("insufficient stock: have %d, need %d", p.Stock, quantity)
	}
	p.Stock -= quantity
	return nil
}

// AddStock adds to the stock
func (p *Product) AddStock(quantity int) {
	p.Stock += quantity
}

// TotalValue returns total value of stock
func (p *Product) TotalValue() float64 {
	return p.Price * float64(p.Stock)
}
