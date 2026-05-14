package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/bek-12/bm-software-api/db"
	"github.com/bek-12/bm-software-api/models"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// generateToken creates a signed JWT for the given user.
func generateToken(userID int, username string) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}

// Login godoc
// POST /api/auth/login
func Login(c *gin.Context) {
	var input models.LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Use sql.NullString for nullable columns to avoid scan errors on NULL values
	var (
		userID       int
		username     string
		passwordHash string
		fullName     sql.NullString
		email        sql.NullString
		phone        sql.NullString
		logoURL      sql.NullString
	)

	err := db.DB.QueryRow(
		`SELECT id, username, password_hash,
		        COALESCE(full_name, ''), COALESCE(email, ''),
		        COALESCE(phone, ''), COALESCE(logo_url, '')
		 FROM users WHERE username = $1`,
		input.Username,
	).Scan(&userID, &username, &passwordHash,
		&fullName, &email, &phone, &logoURL)

	if err == sql.ErrNoRows {
		// Return 401 — do not reveal whether the username exists
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid username or password"})
		return
	}
	if err != nil {
		log.Printf("Login DB error for user %q: %v", input.Username, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	// Compare the submitted password against the stored bcrypt hash
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid username or password"})
		return
	}

	token, err := generateToken(userID, username)
	if err != nil {
		log.Printf("Login token generation error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":    token,
		"username": username,
	})
}

// ChangePassword godoc
// POST /api/auth/change-password  (protected)
func ChangePassword(c *gin.Context) {
	var input models.ChangePasswordInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetInt("user_id")

	var hash string
	if err := db.DB.QueryRow(
		`SELECT password_hash FROM users WHERE id = $1`, userID,
	).Scan(&hash); err != nil {
		log.Printf("ChangePassword DB error for user_id %d: %v", userID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user not found"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(input.CurrentPassword)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "current password is incorrect"})
		return
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Printf("ChangePassword bcrypt error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
		return
	}

	if _, err := db.DB.Exec(
		`UPDATE users SET password_hash = $1 WHERE id = $2`, string(newHash), userID,
	); err != nil {
		log.Printf("ChangePassword update error for user_id %d: %v", userID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "password updated successfully"})
}

// UpdateProfile godoc
// PUT /api/auth/profile  (protected)
func UpdateProfile(c *gin.Context) {
	var input models.UpdateProfileInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetInt("user_id")

	_, err := db.DB.Exec(
		`UPDATE users
		 SET full_name = $1, email = $2, phone = $3, logo_url = $4
		 WHERE id = $5`,
		nullableStr(input.FullName),
		nullableStr(input.Email),
		nullableStr(input.Phone),
		nullableStr(input.LogoURL),
		userID,
	)
	if err != nil {
		log.Printf("UpdateProfile DB error for user_id %d: %v", userID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update profile"})
		return
	}

	// Return the updated user
	user, err := fetchUser(userID)
	if err != nil {
		log.Printf("UpdateProfile fetch error for user_id %d: %v", userID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch updated profile"})
		return
	}
	c.JSON(http.StatusOK, user)
}

// GetProfile godoc
// GET /api/auth/profile  (protected)
func GetProfile(c *gin.Context) {
	userID := c.GetInt("user_id")

	user, err := fetchUser(userID)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	if err != nil {
		log.Printf("GetProfile DB error for user_id %d: %v", userID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	c.JSON(http.StatusOK, user)
}

// ─── Helpers ──────────────────────────────────────────────────────────────────

// fetchUser loads a user by ID, safely handling NULL columns.
func fetchUser(userID int) (*models.User, error) {
	var u models.User
	var fullName, email, phone, logoURL sql.NullString

	err := db.DB.QueryRow(
		`SELECT id, username, COALESCE(full_name,''), COALESCE(email,''),
		        COALESCE(phone,''), COALESCE(logo_url,''), created_at
		 FROM users WHERE id = $1`, userID,
	).Scan(&u.ID, &u.Username, &fullName, &email, &phone, &logoURL, &u.CreatedAt)

	if err != nil {
		return nil, err
	}

	u.FullName = fullName.String
	u.Email = email.String
	u.Phone = phone.String
	u.LogoURL = logoURL.String
	return &u, nil
}

// nullableStr converts an empty string to nil so Postgres stores NULL instead of "".
func nullableStr(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}
