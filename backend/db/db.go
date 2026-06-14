package db

import (
	"database/sql"
	"log"
	"os"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func Init() {
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "/app/data/greenapple.db"
	}

	var err error
	DB, err = sql.Open("sqlite", path)
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatalf("failed to ping db: %v", err)
	}

	migrate()
}

func migrate() {
	schema := `
	CREATE TABLE IF NOT EXISTS serial_numbers (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		material_code   TEXT NOT NULL,
		serial_number   TEXT NOT NULL UNIQUE,
		product_name    TEXT,
		is_valid        INTEGER NOT NULL DEFAULT 1,
		created_at      DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS orders (
		id                   INTEGER PRIMARY KEY AUTOINCREMENT,
		razorpay_order_id    TEXT UNIQUE NOT NULL,
		razorpay_payment_id  TEXT,
		razorpay_signature   TEXT,
		amount               INTEGER NOT NULL,
		currency             TEXT NOT NULL DEFAULT 'INR',
		status               TEXT NOT NULL DEFAULT 'created',
		customer_name        TEXT,
		customer_email       TEXT,
		customer_phone       TEXT,
		product_info         TEXT,
		created_at           DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at           DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS bfl_validation_log (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		material_code   TEXT,
		serial_number   TEXT,
		dealer_code     TEXT,
		response_status TEXT,
		response_msg    TEXT,
		created_at      DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`

	if _, err := DB.Exec(schema); err != nil {
		log.Fatalf("migration failed: %v", err)
	}
}
