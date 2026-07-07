package handler

import (
	"errors"
	"net/http"

	"ecommerce/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ReviewHandler handles presentation layer logic for reviews and rating requests.
type ReviewHandler struct {
	svc *service.ReviewService
}

// NewReviewHandler constructs a new ReviewHandler.
func NewReviewHandler(svc *service.ReviewService) *ReviewHandler {
	return &ReviewHandler{svc: svc}
}

type SubmitReviewRequest struct {
	Rating int    `json:"rating" binding:"required"`
	Title  string `json:"title"`
	Body   string `json:"body"`
}

type VoteReviewRequest struct {
	IsHelpful *bool `json:"is_helpful" binding:"required"`
}

// Submit handles the HTTP POST request to submit a customer review on `/api/v1/products/:id/reviews`.
func (h *ReviewHandler) Submit(c *gin.Context) {
	productID := c.Param("id")
	if _, err := uuid.Parse(productID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id format"})
		return
	}

	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	userID := userIDVal.(string)

	var req SubmitReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	rev, err := h.svc.SubmitReview(c.Request.Context(), userID, productID, req.Rating, req.Title, req.Body)
	if err != nil {
		if errors.Is(err, service.ErrInvalidRating) || errors.Is(err, service.ErrReviewDuplicate) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, service.ErrNotPurchased) {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusCreated, rev)
}

// List handles the HTTP GET request to list reviews for a product on `/api/v1/products/:id/reviews`.
func (h *ReviewHandler) List(c *gin.Context) {
	productID := c.Param("id")
	if _, err := uuid.Parse(productID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id format"})
		return
	}

	sort := c.Query("sort") // "helpfulness" or "newest"
	reviews, err := h.svc.GetProductReviews(c.Request.Context(), productID, sort)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve reviews"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"items": reviews})
}

// Vote handles the HTTP POST request to cast/change a helpfulness vote on `/api/v1/reviews/:id/vote`.
func (h *ReviewHandler) Vote(c *gin.Context) {
	reviewID := c.Param("id")
	if _, err := uuid.Parse(reviewID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid review id format"})
		return
	}

	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	userID := userIDVal.(string)

	var req VoteReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	vote, err := h.svc.VoteReview(c.Request.Context(), userID, reviewID, *req.IsHelpful)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to record vote"})
		return
	}

	c.JSON(http.StatusOK, vote)
}
