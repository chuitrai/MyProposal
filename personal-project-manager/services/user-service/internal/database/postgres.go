package database

import (
	"fmt"
	"log"
	"os"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func NewPostgresDB() (*sqlx.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, fmt.Errorf("DATABASE_URL environment variable is not set")
	}

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * 60)
	log.Println("Connected to Postgres database successfully")

	return db, nil
}

// RunMigrations chạy các lệnh SQL migration để tạo bảng nếu chưa có
// Trong thực tế nên dùng tool migration chuyên nghiệp (golang-migrate, goose...)
// func RunMigrations(db *sqlx.DB) {
// 	query := `
// 	CREATE TABLE IF NOT EXISTS users (
// 		id SERIAL PRIMARY KEY,
// 		email VARCHAR(255) UNIQUE NOT NULL,
// 		password VARCHAR(255) NOT NULL,
// 		role VARCHAR(50) DEFAULT 'user',
// 		full_name VARCHAR(255),
// 		avatar VARCHAR(255),
// 		is_active BOOLEAN DEFAULT TRUE,
// 		last_login TIMESTAMP,
// 		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
// 		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
// 	);
// 	`
// 	_, err := db.Exec(query)
// 	if err != nil {
// 		log.Fatalf("Migration failed: %v", err)
// 	}
// }


