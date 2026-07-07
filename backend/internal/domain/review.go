package domain

import "time"

// Review represents a customer review for a product.
type Review struct {
	ID           string    `json:"id"`
	ProductID    string    `json:"product_id"`
	UserID       *string   `json:"user_id,omitempty"`
	UserEmail    string    `json:"user_email,omitempty"`
	Rating       int       `json:"rating"`
	Title        string    `json:"title"`
	Body         string    `json:"body"`
	IsHidden     bool      `json:"is_hidden"`
	HelpfulCount int       `json:"helpful_count"`
	CreatedAt    time.Time `json:"created_at"`
}

// ReviewVote represents a helpfulness vote cast by a user on a review.
type ReviewVote struct {
	ID        string    `json:"id"`
	ReviewID  string    `json:"review_id"`
	UserID    string    `json:"user_id"`
	IsHelpful bool      `json:"is_helpful"`
	CreatedAt time.Time `json:"created_at"`
}
