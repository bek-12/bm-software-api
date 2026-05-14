package models

import "time"

type Project struct {
	ID           int       `json:"id"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	TechStack    []string  `json:"techStack"`
	Status       string    `json:"status"`
	CoverImage   string    `json:"coverImage"`
	LiveDemo     string    `json:"liveDemo"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type ProjectInput struct {
	Title       string   `json:"title"       binding:"required"`
	Description string   `json:"description"`
	TechStack   []string `json:"techStack"`
	Status      string   `json:"status"`
	CoverImage  string   `json:"coverImage"`
	LiveDemo    string   `json:"liveDemo"`
}
