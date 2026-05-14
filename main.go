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
	// Load .env (ignore error in production where env vars are set directly)
	_ = godotenv.Load()

	// Connect to Neon PostgreSQL and run migrations
	db.Connect()

	// Seed default admin user
	seedAdmin()

	// Seed default projects
	seedProjects()

	// Set up Gin
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// CORS — allow configured origins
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

// seedAdmin creates the default admin user if no users exist.
func seedAdmin() {
	var count int
	db.DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count)
	if count > 0 {
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte("BMSoftware2025!"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("failed to hash seed password: %v", err)
	}

	_, err = db.DB.Exec(
		`INSERT INTO users (username, password_hash, full_name, email, phone)
		 VALUES ($1, $2, $3, $4, $5)`,
		"bmadmin", string(hash), "Bereket Mebratu",
		"mebratubereket94@gmail.com", "+251 944 250 799",
	)
	if err != nil {
		log.Printf("seed admin warning: %v", err)
		return
	}
	fmt.Println("✓ Default admin user seeded (bmadmin)")
}

// seedProjects inserts the 2 real projects if the table is empty.
func seedProjects() {
	var count int
	db.DB.QueryRow(`SELECT COUNT(*) FROM projects`).Scan(&count)
	if count > 0 {
		return
	}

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

	for _, p := range projects {
		_, err := db.DB.Exec(
			`INSERT INTO projects (title, description, tech_stack, status, cover_image_url)
			 VALUES ($1, $2, $3, 'active', $4)`,
			p.title, p.description, pq.Array(p.techStack), p.coverImage,
		)
		if err != nil {
			log.Printf("seed project warning (%s): %v", p.title, err)
		}
	}
	fmt.Println("✓ Default projects seeded")
}
