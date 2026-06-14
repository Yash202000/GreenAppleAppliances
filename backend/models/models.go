package models

import "time"

type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

type User struct {
	ID              int64     `json:"id"`
	Email           string    `json:"email"`
	Name            string    `json:"name"`
	Phone           string    `json:"phone"`
	Role            Role      `json:"role"`
	IsActive        bool      `json:"isActive"`
	PasswordChanged bool      `json:"passwordChanged"`
	CreatedAt       time.Time `json:"createdAt"`
}

type Product struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       int       `json:"price"` // paise
	MRP         int       `json:"mrp"`   // paise
	Category    string    `json:"category"`
	ImageURL    string    `json:"imageUrl"`
	Stock       int       `json:"stock"`
	IsActive    bool      `json:"isActive"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type Order struct {
	ID                int64     `json:"id"`
	RazorpayOrderID   string    `json:"razorpayOrderId"`
	RazorpayPaymentID string    `json:"razorpayPaymentId,omitempty"`
	Amount            int       `json:"amount"` // paise
	Currency          string    `json:"currency"`
	Status            string    `json:"status"`
	CustomerName      string    `json:"customerName"`
	CustomerEmail     string    `json:"customerEmail"`
	CustomerPhone     string    `json:"customerPhone"`
	ProductInfo       string    `json:"productInfo"`
	UserID            *int64    `json:"userId,omitempty"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

type AdminStats struct {
	TotalOrders   int `json:"totalOrders"`
	TotalRevenue  int `json:"totalRevenue"` // paise
	TotalUsers    int `json:"totalUsers"`
	TotalProducts int `json:"totalProducts"`
	PaidOrders    int `json:"paidOrders"`
}
