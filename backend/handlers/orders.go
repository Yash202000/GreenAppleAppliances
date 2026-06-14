package handlers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"greenapple-backend/db"
	"log"
	"net/http"
	"os"

	"github.com/razorpay/razorpay-go"
)

type createOrderRequest struct {
	Amount        int    `json:"amount"` // in paise (100 = ₹1)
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

// CreateOrder creates a Razorpay order and stores it in DB.
// POST /api/orders/create
func CreateOrder(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req createOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Amount <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid request"})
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
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "payment gateway error"})
		return
	}

	orderID := fmt.Sprintf("%v", body["id"])

	_, dbErr := db.DB.Exec(
		`INSERT INTO orders (razorpay_order_id, amount, currency, customer_name, customer_email, customer_phone, product_info)
		 VALUES (?, ?, 'INR', ?, ?, ?, ?)`,
		orderID, req.Amount, req.CustomerName, req.CustomerEmail, req.CustomerPhone, req.ProductInfo,
	)
	if dbErr != nil {
		log.Printf("db insert order error: %v", dbErr)
	}

	json.NewEncoder(w).Encode(createOrderResponse{
		OrderID:  orderID,
		Amount:   req.Amount,
		Currency: "INR",
		KeyID:    os.Getenv("RAZORPAY_KEY_ID"),
	})
}

// VerifyPayment verifies the Razorpay payment signature.
// POST /api/orders/verify
func VerifyPayment(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req verifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid request"})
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

func verifySignature(orderID, paymentID, signature string) bool {
	secret := os.Getenv("RAZORPAY_KEY_SECRET")
	payload := orderID + "|" + paymentID
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}
