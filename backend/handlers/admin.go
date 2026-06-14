package handlers

import (
	"encoding/json"
	"greenapple-backend/db"
	"greenapple-backend/models"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func AdminStats(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var stats models.AdminStats

	db.DB.QueryRow(`SELECT COUNT(*) FROM orders`).Scan(&stats.TotalOrders)
	db.DB.QueryRow(`SELECT COALESCE(SUM(amount),0) FROM orders WHERE status='paid'`).Scan(&stats.TotalRevenue)
	db.DB.QueryRow(`SELECT COUNT(*) FROM users WHERE role='user'`).Scan(&stats.TotalUsers)
	db.DB.QueryRow(`SELECT COUNT(*) FROM products WHERE is_active=1`).Scan(&stats.TotalProducts)
	db.DB.QueryRow(`SELECT COUNT(*) FROM orders WHERE status='paid'`).Scan(&stats.PaidOrders)

	json.NewEncoder(w).Encode(stats)
}

func AdminListOrders(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rows, err := db.DB.Query(
		`SELECT id, razorpay_order_id, COALESCE(razorpay_payment_id,''), amount, currency, status,
		        COALESCE(customer_name,''), COALESCE(customer_email,''), COALESCE(customer_phone,''),
		        COALESCE(product_info,''), COALESCE(user_id,0), created_at, updated_at
		 FROM orders ORDER BY created_at DESC LIMIT 500`,
	)
	if err != nil {
		serverError(w, "db error")
		return
	}
	defer rows.Close()

	orders := []models.Order{}
	for rows.Next() {
		var o models.Order
		var userID int64
		if err := rows.Scan(
			&o.ID, &o.RazorpayOrderID, &o.RazorpayPaymentID, &o.Amount, &o.Currency, &o.Status,
			&o.CustomerName, &o.CustomerEmail, &o.CustomerPhone, &o.ProductInfo, &userID,
			&o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			continue
		}
		if userID != 0 {
			o.UserID = &userID
		}
		orders = append(orders, o)
	}
	json.NewEncoder(w).Encode(orders)
}

func AdminUpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		badRequest(w, "invalid order id")
		return
	}

	var body struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Status == "" {
		badRequest(w, "status is required")
		return
	}

	valid := map[string]bool{"created": true, "paid": true, "shipped": true, "delivered": true, "cancelled": true}
	if !valid[body.Status] {
		badRequest(w, "invalid status value")
		return
	}

	_, err = db.DB.Exec(
		`UPDATE orders SET status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		body.Status, id,
	)
	if err != nil {
		serverError(w, "failed to update order")
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "order status updated"})
}

func AdminListUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rows, err := db.DB.Query(
		`SELECT id, email, name, COALESCE(phone,''), role, is_active, created_at FROM users ORDER BY created_at DESC`,
	)
	if err != nil {
		serverError(w, "db error")
		return
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.Phone, &u.Role, &u.IsActive, &u.CreatedAt); err != nil {
			continue
		}
		users = append(users, u)
	}
	json.NewEncoder(w).Encode(users)
}

func AdminToggleUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		badRequest(w, "invalid user id")
		return
	}

	_, err = db.DB.Exec(
		`UPDATE users SET is_active = CASE WHEN is_active=1 THEN 0 ELSE 1 END, updated_at=CURRENT_TIMESTAMP WHERE id=? AND role='user'`,
		id,
	)
	if err != nil {
		serverError(w, "failed to update user")
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "user status toggled"})
}
