package models

import "time"

type User struct {
	ID           string       `json:"id"`
	SecretCode   string       `json:"secretCode"`
	Name         string       `json:"name"`
	Email        string       `json:"email"`
	IsAdmin      bool         `json:"isAdmin"`
	Complaints   []Complaint  `json:"complaints"`
}

type Complaint struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Summary   string    `json:"summary"`
	Rating    int       `json:"rating"`
	UserID    string    `json:"userId"`
	Resolved  bool      `json:"resolved"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}


