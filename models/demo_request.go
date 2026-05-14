package models

import "time"

type DemoRequest struct {
	ID           int       `json:"id"`
	FullName     string    `json:"fullName"`
	CompanyName  string    `json:"companyName"`
	Email        string    `json:"email"`
	Phone        string    `json:"phone"`
	InterestedIn string    `json:"interestedIn"`
	Message      string    `json:"message"`
	Status       string    `json:"status"`
	SubmittedAt  time.Time `json:"submittedAt"`
}

type DemoRequestInput struct {
	FullName     string `json:"fullName"     binding:"required"`
	CompanyName  string `json:"companyName"`
	Email        string `json:"email"        binding:"required,email"`
	Phone        string `json:"phone"`
	InterestedIn string `json:"interestedIn"`
	Message      string `json:"message"      binding:"required"`
}

type UpdateStatusInput struct {
	Status string `json:"status" binding:"required"`
}
