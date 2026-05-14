package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/bek-12/bm-software-api/db"
	"github.com/bek-12/bm-software-api/routes"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	// Load .env (ignored in production where env vars are injected directly)
	_ = godotenv.Load()

	// Connect to Neon PostgreSQL and run migrations
	db.Connect()

	// Seed default data — safe to call on every restart (ON CONFLICT DO NOTHING)
	seedAdmin()
	seedProjects()

	// Gin mode
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// CORS
	allowedOrigins := strings.Split(os.Getenv("ALLOWED_ORIGINS"), ",")
	r.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	routes.Register(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("✓ BM Software API running on :%s\n", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// seedAdmin upserts the default admin user using ON CONFLICT DO NOTHING.
// Safe to call on every startup — will not overwrite an existing user.
func seedAdmin() {
	hash, err := bcrypt.GenerateFromPassword([]byte("BMSoftware2025!"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("seedAdmin: failed to hash password: %v", err)
	}

	result, err := db.DB.Exec(
		`INSERT INTO users (username, password_hash, full_name, email, phone)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (username) DO NOTHING`,
		"bmadmin",
		string(hash),
		"Bereket Mebratu",
		"mebratubereket94@gmail.com",
		"+251 944 250 799",
	)
	if err != nil {
		log.Fatalf("seedAdmin: insert failed: %v", err)
	}

	n, _ := result.RowsAffected()
	if n > 0 {
		fmt.Println("✓ Default admin user seeded (bmadmin / BMSoftware2025!)")
	} else {
		fmt.Println("✓ Admin user already exists — skipped seed")
	}
}

// seedProjects inserts the 2 real projects using ON CONFLICT DO NOTHING on title.
func seedProjects() {
	projects := []struct {
		title       string
		description string
		techStack   []string
		coverImage  string
	}{
		{
			title: "Pharmacy Inventory ERP",
			description: "A comprehensive pharmacy management platform that streamlines inventory tracking, " +
				"supplier management, stock alerts, and sales reporting. Built to help pharmacies eliminate " +
				"manual errors, reduce waste, and maintain full regulatory compliance — all from a single " +
				"intelligent dashboard.",
			techStack:  []string{"React", "Tailwind CSS", "Go"},
			coverImage: "https://images.unsplash.com/photo-1587854692152-cbe660dbde88?w=800&q=80",
		},
		{
			title: "Café Menu Management System",
			description: "A modern digital menu and order management system designed for cafés and restaurants. " +
				"Enables real-time menu updates, category management, item availability toggling, and daily " +
				"specials — giving café owners full control of their menu from any device without technical knowledge.",
			techStack:  []string{"React", "Tailwind CSS", "Go"},
			coverImage: "https://images.unsplash.com/photo-1554118811-1e0d58224f24?w=800&q=80",
		},
	}

	seeded := 0
	for _, p := range projects {
		result, err := db.DB.Exec(
			`INSERT INTO projects (title, description, tech_stack, status, cover_image_url)
			 VALUES ($1, $2, $3, 'active', $4)
			 ON CONFLICT (title) DO NOTHING`,
			p.title, p.description, pq.Array(p.techStack), p.coverImage,
		)
		if err != nil {
			log.Printf("seedProjects: warning for %q: %v", p.title, err)
			continue
		}
		n, _ := result.RowsAffected()
		seeded += int(n)
	}

	if seeded > 0 {
		fmt.Printf("✓ %d default project(s) seeded\n", seeded)
	} else {
		fmt.Println("✓ Projects already exist — skipped seed")
	}
}
