package main

import (
	"greenapple-backend/db"
	"greenapple-backend/handlers"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	db.Init()

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"https://greenappleappliances.com"},
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "Authorization"},
		MaxAge:         300,
	}))

	r.Get("/api/health", handlers.Health)

	// Razorpay payment routes
	r.Post("/api/orders/create", handlers.CreateOrder)
	r.Post("/api/orders/verify", handlers.VerifyPayment)

	// BFL serial number validation
	r.Post("/api/serial/validate", handlers.ValidateSerial)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("greenapple backend listening on :%s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatal(err)
	}
}
