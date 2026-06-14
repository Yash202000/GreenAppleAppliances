package main

import (
	"greenapple-backend/db"
	"greenapple-backend/handlers"
	"greenapple-backend/middleware"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	// Load .env if present (local dev). In Docker, vars come from compose.
	_ = godotenv.Load()

	db.Init()

	// Seed default admin (INSERT OR IGNORE — safe to call every startup)
	hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("failed to hash seed password: %v", err)
	}
	db.Seed(string(hash))

	r := chi.NewRouter()
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://greenappleappliances.com", "http://localhost"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Public
	r.Get("/api/health", handlers.Health)
	r.Get("/api/products", handlers.ListProducts)

	// Auth
	r.Post("/api/auth/signup", handlers.Signup)
	r.Post("/api/auth/login", handlers.Login)
	r.Post("/api/auth/logout", handlers.Logout)
	r.With(middleware.RequireAuth).Get("/api/auth/me", handlers.Me)
	r.With(middleware.RequireAuth).Post("/api/auth/change-password", handlers.ChangePassword)

	// Orders — create/verify accept both guest and auth users
	r.Post("/api/orders/create", handlers.CreateOrder)
	r.Post("/api/orders/verify", handlers.VerifyPayment)
	r.With(middleware.RequireAuth).Get("/api/orders/mine", handlers.MyOrders)

	// BFL serial validation
	r.Post("/api/serial/validate", handlers.ValidateSerial)

	// Serve frontend static files (local dev — in Docker, nginx handles this)
	frontendDir := os.Getenv("FRONTEND_DIR")
	if frontendDir == "" {
		frontendDir = "../frontend"
	}
	fs := http.FileServer(http.Dir(frontendDir))
	r.Handle("/*", fs)

	// Admin routes — require auth + admin role
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth)
		r.Use(middleware.RequireAdmin)

		r.Get("/api/admin/stats", handlers.AdminStats)
		r.Get("/api/admin/orders", handlers.AdminListOrders)
		r.Patch("/api/admin/orders/{id}/status", handlers.AdminUpdateOrderStatus)
		r.Get("/api/admin/users", handlers.AdminListUsers)
		r.Patch("/api/admin/users/{id}/toggle", handlers.AdminToggleUser)

		r.Get("/api/admin/products", handlers.AdminListProducts)
		r.Post("/api/products", handlers.CreateProduct)
		r.Put("/api/products/{id}", handlers.UpdateProduct)
		r.Delete("/api/products/{id}", handlers.DeleteProduct)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("greenapple backend listening on :%s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatal(err)
	}
}
