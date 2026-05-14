package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/bek-12/bm-software-api/db"
	"github.com/bek-12/bm-software-api/models"
	"github.com/gin-gonic/gin"
)

// CreateDemoRequest godoc
// POST /api/demo-requests  (public)
func CreateDemoRequest(c *gin.Context) {
	var input models.DemoRequestInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var r models.DemoRequest
	err := db.DB.QueryRow(
		`INSERT INTO demo_requests (full_name, company_name, email, phone, interested_in, message)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, full_name, COALESCE(company_name,''), email,
		           COALESCE(phone,''), COALESCE(interested_in,''),
		           COALESCE(message,''), status, created_at`,
		input.FullName, input.CompanyName, input.Email,
		input.Phone, input.InterestedIn, input.Message,
	).Scan(
		&r.ID, &r.FullName, &r.CompanyName, &r.Email,
		&r.Phone, &r.InterestedIn, &r.Message, &r.Status, &r.SubmittedAt,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save request"})
		return
	}
	c.JSON(http.StatusCreated, r)
}

// GetDemoRequests godoc
// GET /api/demo-requests  (protected)
func GetDemoRequests(c *gin.Context) {
	rows, err := db.DB.Query(
		`SELECT id, full_name, COALESCE(company_name,''), email,
		        COALESCE(phone,''), COALESCE(interested_in,''),
		        COALESCE(message,''), status, created_at
		 FROM demo_requests ORDER BY created_at DESC`,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch requests"})
		return
	}
	defer rows.Close()

	requests := []models.DemoRequest{}
	for rows.Next() {
		var r models.DemoRequest
		if err := rows.Scan(
			&r.ID, &r.FullName, &r.CompanyName, &r.Email,
			&r.Phone, &r.InterestedIn, &r.Message, &r.Status, &r.SubmittedAt,
		); err != nil {
			continue
		}
		requests = append(requests, r)
	}
	c.JSON(http.StatusOK, requests)
}

// UpdateDemoRequestStatus godoc
// PUT /api/demo-requests/:id  (protected)
func UpdateDemoRequestStatus(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var input models.UpdateStatusInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var r models.DemoRequest
	err = db.DB.QueryRow(
		`UPDATE demo_requests SET status = $1 WHERE id = $2
		 RETURNING id, full_name, COALESCE(company_name,''), email,
		           COALESCE(phone,''), COALESCE(interested_in,''),
		           COALESCE(message,''), status, created_at`,
		input.Status, id,
	).Scan(
		&r.ID, &r.FullName, &r.CompanyName, &r.Email,
		&r.Phone, &r.InterestedIn, &r.Message, &r.Status, &r.SubmittedAt,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "request not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update status"})
		return
	}
	c.JSON(http.StatusOK, r)
}

// DeleteDemoRequest godoc
// DELETE /api/demo-requests/:id  (protected)
func DeleteDemoRequest(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	res, err := db.DB.Exec(`DELETE FROM demo_requests WHERE id = $1`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete request"})
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "request not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "request deleted"})
}
