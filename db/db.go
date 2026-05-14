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
	// Drop tables that may have been created with wrong schema in a previous run,
	// then recreate them with the correct schema.
	// CASCADE ensures dependent objects are also dropped.
	drops := []string{
		`DROP TABLE IF EXISTS demo_requests CASCADE`,
		`DROP TABLE IF EXISTS projects CASCADE`,
		`DROP TABLE IF EXISTS users CASCADE`,
	}
	for _, q := range drops {
		if _, err := DB.Exec(q); err != nil {
			log.Fatalf("drop table failed: %v", err)
		}
	}

	creates := []string{
		// ── users ──────────────────────────────────────────────────────────────
		`CREATE TABLE users (
			id            SERIAL PRIMARY KEY,
			username      VARCHAR(50)  UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			full_name     VARCHAR(100),
			email         VARCHAR(100),
			phone         VARCHAR(20),
			logo_url      TEXT,
			created_at    TIMESTAMP DEFAULT NOW()
		)`,

		// ── projects ───────────────────────────────────────────────────────────
		`CREATE TABLE projects (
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

		// ── demo_requests ──────────────────────────────────────────────────────
		`CREATE TABLE demo_requests (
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

	for _, q := range creates {
		if _, err := DB.Exec(q); err != nil {
			log.Fatalf("create table failed: %v\nQuery: %s", err, q)
		}
	}
	fmt.Println("✓ Database migrations complete")
}
