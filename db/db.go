package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

var DB *sql.DB

// Connect opens the Postgres connection and runs migrations.
func Connect() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	var err error
	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}

	fmt.Println("✓ Connected to Neon PostgreSQL")
	migrate()
}

func migrate() {
	// Use CREATE TABLE IF NOT EXISTS — NEVER drop tables.
	// Dropping tables on startup destroys all user data (passwords, requests, projects).
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id            SERIAL PRIMARY KEY,
			username      VARCHAR(50)  UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			full_name     VARCHAR(100),
			email         VARCHAR(100),
			phone         VARCHAR(20),
			logo_url      TEXT,
			created_at    TIMESTAMP DEFAULT NOW()
		)`,

		`CREATE TABLE IF NOT EXISTS projects (
			id              SERIAL PRIMARY KEY,
			title           VARCHAR(100) UNIQUE NOT NULL,
			description     TEXT,
			tech_stack      TEXT[],
			status          VARCHAR(20) DEFAULT 'active',
			cover_image_url TEXT,
			live_demo_url   TEXT,
			created_at      TIMESTAMP DEFAULT NOW(),
			updated_at      TIMESTAMP DEFAULT NOW()
		)`,

		`CREATE TABLE IF NOT EXISTS demo_requests (
			id            SERIAL PRIMARY KEY,
			full_name     VARCHAR(100) NOT NULL,
			company_name  VARCHAR(100),
			email         VARCHAR(100) NOT NULL,
			phone         VARCHAR(20),
			interested_in VARCHAR(100),
			message       TEXT,
			status        VARCHAR(20) DEFAULT 'new',
			created_at    TIMESTAMP DEFAULT NOW()
		)`,
	}

	for _, q := range queries {
		if _, err := DB.Exec(q); err != nil {
			log.Fatalf("migration failed: %v", err)
		}
	}
	fmt.Println("✓ Database migrations complete")
}
