package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/bek-12/bm-software-api/db"
	"github.com/bek-12/bm-software-api/models"
	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

// scanProject reads a project row (with pq.Array for tech_stack).
func scanProject(row *sql.Row) (*models.Project, error) {
	p := &models.Project{}
	err := row.Scan(
		&p.ID, &p.Title, &p.Description,
		pq.Array(&p.TechStack),
		&p.Status, &p.CoverImage, &p.LiveDemo,
		&p.CreatedAt, &p.UpdatedAt,
	)
	return p, err
}

// GetProjects godoc
// GET /api/projects  (public)
func GetProjects(c *gin.Context) {
	rows, err := db.DB.Query(
		`SELECT id, title, description, tech_stack, status,
		        COALESCE(cover_image_url,''), COALESCE(live_demo_url,''),
		        created_at, updated_at
		 FROM projects ORDER BY created_at DESC`,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch projects"})
		return
	}
	defer rows.Close()

	projects := []models.Project{}
	for rows.Next() {
		var p models.Project
		if err := rows.Scan(
			&p.ID, &p.Title, &p.Description,
			pq.Array(&p.TechStack),
			&p.Status, &p.CoverImage, &p.LiveDemo,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			continue
		}
		projects = append(projects, p)
	}
	c.JSON(http.StatusOK, projects)
}

// GetProject godoc
// GET /api/projects/:id  (public)
func GetProject(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var p models.Project
	err = db.DB.QueryRow(
		`SELECT id, title, description, tech_stack, status,
		        COALESCE(cover_image_url,''), COALESCE(live_demo_url,''),
		        created_at, updated_at
		 FROM projects WHERE id = $1`, id,
	).Scan(
		&p.ID, &p.Title, &p.Description,
		pq.Array(&p.TechStack),
		&p.Status, &p.CoverImage, &p.LiveDemo,
		&p.CreatedAt, &p.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	c.JSON(http.StatusOK, p)
}

// CreateProject godoc
// POST /api/projects  (protected)
func CreateProject(c *gin.Context) {
	var input models.ProjectInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.Status == "" {
		input.Status = "active"
	}

	var p models.Project
	err := db.DB.QueryRow(
		`INSERT INTO projects (title, description, tech_stack, status, cover_image_url, live_demo_url)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, title, description, tech_stack, status,
		           COALESCE(cover_image_url,''), COALESCE(live_demo_url,''),
		           created_at, updated_at`,
		input.Title, input.Description, pq.Array(input.TechStack),
		input.Status, input.CoverImage, input.LiveDemo,
	).Scan(
		&p.ID, &p.Title, &p.Description,
		pq.Array(&p.TechStack),
		&p.Status, &p.CoverImage, &p.LiveDemo,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create project"})
		return
	}
	c.JSON(http.StatusCreated, p)
}

// UpdateProject godoc
// PUT /api/projects/:id  (protected)
func UpdateProject(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var input models.ProjectInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var p models.Project
	err = db.DB.QueryRow(
		`UPDATE projects
		 SET title = $1, description = $2, tech_stack = $3, status = $4,
		     cover_image_url = $5, live_demo_url = $6, updated_at = NOW()
		 WHERE id = $7
		 RETURNING id, title, description, tech_stack, status,
		           COALESCE(cover_image_url,''), COALESCE(live_demo_url,''),
		           created_at, updated_at`,
		input.Title, input.Description, pq.Array(input.TechStack),
		input.Status, input.CoverImage, input.LiveDemo, id,
	).Scan(
		&p.ID, &p.Title, &p.Description,
		pq.Array(&p.TechStack),
		&p.Status, &p.CoverImage, &p.LiveDemo,
		&p.CreatedAt, &p.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update project"})
		return
	}
	c.JSON(http.StatusOK, p)
}

// DeleteProject godoc
// DELETE /api/projects/:id  (protected)
func DeleteProject(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	res, err := db.DB.Exec(`DELETE FROM projects WHERE id = $1`, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete project"})
		return
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "project deleted"})
}
