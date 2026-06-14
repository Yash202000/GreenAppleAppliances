package db

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func Init() {
	path := os.Getenv("DB_PATH")
	if path == "" {
		path = "/app/data/greenapple.db"
	}

	// Create the directory if it doesn't exist (needed on fresh clone)
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatalf("failed to create db directory: %v", err)
		}
	}

	var err error
	DB, err = sql.Open("sqlite", path)
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	DB.SetMaxOpenConns(1) // sqlite is single-writer

	if err = DB.Ping(); err != nil {
		log.Fatalf("failed to ping db: %v", err)
	}

	migrate()
}

func migrate() {
	schema := `
	PRAGMA journal_mode=WAL;
	PRAGMA foreign_keys=ON;

	CREATE TABLE IF NOT EXISTS users (
		id               INTEGER PRIMARY KEY AUTOINCREMENT,
		email            TEXT UNIQUE NOT NULL,
		password_hash    TEXT NOT NULL,
		name             TEXT NOT NULL,
		phone            TEXT,
		role             TEXT NOT NULL DEFAULT 'user',
		is_active        INTEGER NOT NULL DEFAULT 1,
		password_changed INTEGER NOT NULL DEFAULT 1,
		created_at       DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at       DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS products (
		id          INTEGER PRIMARY KEY AUTOINCREMENT,
		name        TEXT NOT NULL,
		description TEXT,
		price       INTEGER NOT NULL DEFAULT 0,
		mrp         INTEGER NOT NULL DEFAULT 0,
		category    TEXT NOT NULL DEFAULT 'tv',
		image_url   TEXT,
		stock       INTEGER NOT NULL DEFAULT 0,
		is_active   INTEGER NOT NULL DEFAULT 1,
		created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP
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
		user_id              INTEGER REFERENCES users(id),
		created_at           DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at           DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS serial_numbers (
		id              INTEGER PRIMARY KEY AUTOINCREMENT,
		material_code   TEXT NOT NULL,
		serial_number   TEXT NOT NULL UNIQUE,
		product_name    TEXT,
		is_valid        INTEGER NOT NULL DEFAULT 1,
		created_at      DATETIME DEFAULT CURRENT_TIMESTAMP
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

	// Add column for existing DBs that pre-date this field (ignored if already exists)
	_, _ = DB.Exec(`ALTER TABLE users ADD COLUMN password_changed INTEGER NOT NULL DEFAULT 1`)
}

// Seed inserts the default admin account on first run.
// If the email already exists, it is left untouched (INSERT OR IGNORE).
func Seed(defaultPasswordHash string) {
	_, err := DB.Exec(
		`INSERT OR IGNORE INTO users (email, password_hash, name, role, password_changed)
		 VALUES ('sumeet@greenappleappliances.com', ?, 'Sumeet', 'admin', 0)`,
		defaultPasswordHash,
	)
	if err != nil {
		log.Printf("seed warning: %v", err)
	}
}
