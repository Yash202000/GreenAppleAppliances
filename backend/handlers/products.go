package handlers

import (
	"encoding/json"
	"greenapple-backend/db"
	"greenapple-backend/models"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

type productRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int    `json:"price"` // paise
	MRP         int    `json:"mrp"`   // paise
	Category    string `json:"category"`
	ImageURL    string `json:"imageUrl"`
	Stock       int    `json:"stock"`
	IsActive    bool   `json:"isActive"`
}

// ListProducts — public, lists active products
func ListProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rows, err := db.DB.Query(
		`SELECT id, name, description, price, mrp, category, image_url, stock, is_active, created_at, updated_at
		 FROM products WHERE is_active = 1 ORDER BY id DESC`,
	)
	if err != nil {
		serverError(w, "db error")
		return
	}
	defer rows.Close()

	products := []models.Product{}
	for rows.Next() {
		var p models.Product
		var imgURL *string
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.MRP, &p.Category, &imgURL, &p.Stock, &p.IsActive, &p.CreatedAt, &p.UpdatedAt); err != nil {
			continue
		}
		if imgURL != nil {
			p.ImageURL = *imgURL
		}
		products = append(products, p)
	}
	json.NewEncoder(w).Encode(products)
}

// AdminListProducts — admin only, lists all products including inactive
func AdminListProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rows, err := db.DB.Query(
		`SELECT id, name, description, price, mrp, category, image_url, stock, is_active, created_at, updated_at
		 FROM products ORDER BY id DESC`,
	)
	if err != nil {
		serverError(w, "db error")
		return
	}
	defer rows.Close()

	products := []models.Product{}
	for rows.Next() {
		var p models.Product
		var imgURL *string
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.MRP, &p.Category, &imgURL, &p.Stock, &p.IsActive, &p.CreatedAt, &p.UpdatedAt); err != nil {
			continue
		}
		if imgURL != nil {
			p.ImageURL = *imgURL
		}
		products = append(products, p)
	}
	json.NewEncoder(w).Encode(products)
}

func CreateProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var req productRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		badRequest(w, "product name is required")
		return
	}

	isActive := 1
	if !req.IsActive {
		isActive = 0
	}

	var id int64
	err := db.DB.QueryRow(
		`INSERT INTO products (name, description, price, mrp, category, image_url, stock, is_active)
		 VALUES (?,?,?,?,?,?,?,?) RETURNING id`,
		req.Name, req.Description, req.Price, req.MRP, req.Category, req.ImageURL, req.Stock, isActive,
	).Scan(&id)
	if err != nil {
		serverError(w, "failed to create product")
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{"id": id, "message": "product created"})
}

func UpdateProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		badRequest(w, "invalid product id")
		return
	}

	var req productRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid request body")
		return
	}

	isActive := 1
	if !req.IsActive {
		isActive = 0
	}

	res, err := db.DB.Exec(
		`UPDATE products SET name=?, description=?, price=?, mrp=?, category=?, image_url=?, stock=?, is_active=?, updated_at=?
		 WHERE id=?`,
		req.Name, req.Description, req.Price, req.MRP, req.Category, req.ImageURL, req.Stock, isActive, time.Now(), id,
	)
	if err != nil {
		serverError(w, "failed to update product")
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "product not found"})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "product updated"})
}

func DeleteProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		badRequest(w, "invalid product id")
		return
	}

	// Soft delete
	res, err := db.DB.Exec(`UPDATE products SET is_active=0, updated_at=? WHERE id=?`, time.Now(), id)
	if err != nil {
		serverError(w, "failed to delete product")
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "product not found"})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "product deleted"})
}
