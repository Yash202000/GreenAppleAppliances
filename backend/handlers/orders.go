package handlers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"greenapple-backend/db"
	"greenapple-backend/middleware"
	"greenapple-backend/models"
	"log"
	"net/http"
	"os"

	"github.com/razorpay/razorpay-go"
)

type createOrderRequest struct {
	Amount        int    `json:"amount"` // paise
	CustomerName  string `json:"customerName"`
	CustomerEmail string `json:"customerEmail"`
	CustomerPhone string `json:"customerPhone"`
	ProductInfo   string `json:"productInfo"`
}

type createOrderResponse struct {
	OrderID  string `json:"orderId"`
	Amount   int    `json:"amount"`
	Currency string `json:"currency"`
	KeyID    string `json:"keyId"`
}

type verifyRequest struct {
	RazorpayOrderID   string `json:"razorpayOrderId"`
	RazorpayPaymentID string `json:"razorpayPaymentId"`
	RazorpaySignature string `json:"razorpaySignature"`
}

func CreateOrder(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req createOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Amount <= 0 {
		badRequest(w, "invalid request")
		return
	}

	client := razorpay.NewClient(os.Getenv("RAZORPAY_KEY_ID"), os.Getenv("RAZORPAY_KEY_SECRET"))
	data := map[string]interface{}{
		"amount":   req.Amount,
		"currency": "INR",
		"receipt":  fmt.Sprintf("rcpt_%s", req.CustomerPhone),
	}

	body, err := client.Order.Create(data, nil)
	if err != nil {
		log.Printf("razorpay create order error: %v", err)
		serverError(w, "payment gateway error")
		return
	}

	orderID := fmt.Sprintf("%v", body["id"])

	// Get user if authenticated
	claims := middleware.GetClaims(r)
	var userID *int64
	if claims != nil {
		userID = &claims.UserID
	}

	var dbID int64
	if userID != nil {
		err = db.DB.QueryRow(
			`INSERT INTO orders (razorpay_order_id, amount, currency, customer_name, customer_email, customer_phone, product_info, user_id)
			 VALUES (?,?,?,?,?,?,?,?) RETURNING id`,
			orderID, req.Amount, "INR", req.CustomerName, req.CustomerEmail, req.CustomerPhone, req.ProductInfo, *userID,
		).Scan(&dbID)
	} else {
		err = db.DB.QueryRow(
			`INSERT INTO orders (razorpay_order_id, amount, currency, customer_name, customer_email, customer_phone, product_info)
			 VALUES (?,?,?,?,?,?,?) RETURNING id`,
			orderID, req.Amount, "INR", req.CustomerName, req.CustomerEmail, req.CustomerPhone, req.ProductInfo,
		).Scan(&dbID)
	}
	if err != nil {
		log.Printf("db insert order error: %v", err)
	}

	json.NewEncoder(w).Encode(createOrderResponse{
		OrderID:  orderID,
		Amount:   req.Amount,
		Currency: "INR",
		KeyID:    os.Getenv("RAZORPAY_KEY_ID"),
	})
}

func VerifyPayment(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req verifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "invalid request")
		return
	}

	if !verifySignature(req.RazorpayOrderID, req.RazorpayPaymentID, req.RazorpaySignature) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "signature verification failed"})
		return
	}

	_, err := db.DB.Exec(
		`UPDATE orders SET razorpay_payment_id=?, razorpay_signature=?, status='paid', updated_at=CURRENT_TIMESTAMP
		 WHERE razorpay_order_id=?`,
		req.RazorpayPaymentID, req.RazorpaySignature, req.RazorpayOrderID,
	)
	if err != nil {
		log.Printf("db update order error: %v", err)
	}

	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func MyOrders(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	claims := middleware.GetClaims(r)
	if claims == nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
		return
	}

	rows, err := db.DB.Query(
		`SELECT id, razorpay_order_id, COALESCE(razorpay_payment_id,''), amount, currency, status,
		        COALESCE(customer_name,''), COALESCE(customer_email,''), COALESCE(customer_phone,''),
		        COALESCE(product_info,''), created_at, updated_at
		 FROM orders WHERE user_id=? ORDER BY created_at DESC`,
		claims.UserID,
	)
	if err != nil {
		serverError(w, "db error")
		return
	}
	defer rows.Close()

	orders := []models.Order{}
	for rows.Next() {
		var o models.Order
		if err := rows.Scan(
			&o.ID, &o.RazorpayOrderID, &o.RazorpayPaymentID, &o.Amount, &o.Currency, &o.Status,
			&o.CustomerName, &o.CustomerEmail, &o.CustomerPhone, &o.ProductInfo,
			&o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			continue
		}
		orders = append(orders, o)
	}
	json.NewEncoder(w).Encode(orders)
}

func verifySignature(orderID, paymentID, signature string) bool {
	secret := os.Getenv("RAZORPAY_KEY_SECRET")
	payload := orderID + "|" + paymentID
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}
