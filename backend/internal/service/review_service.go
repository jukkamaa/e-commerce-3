package service

import (
	"context"
	"errors"

	"ecommerce/internal/domain"
	"ecommerce/internal/observability"
	"ecommerce/internal/repo"
)

var (
	ErrInvalidRating   = errors.New("rating must be between 1 and 5")
	ErrNotPurchased    = errors.New("only users who have purchased the product can leave a review")
	ErrReviewDuplicate = errors.New("you have already reviewed this product")
)

// ReviewService coordinates reviews and ratings logic.
type ReviewService struct {
	reviewRepo *repo.ReviewRepo
}

// NewReviewService constructs a new ReviewService.
func NewReviewService(reviewRepo *repo.ReviewRepo) *ReviewService {
	return &ReviewService{reviewRepo: reviewRepo}
}

// SubmitReview handles review submission rules: rating boundary validation and purchase verification.
func (s *ReviewService) SubmitReview(ctx context.Context, userID string, productID string, rating int, title string, body string) (*domain.Review, error) {
	if rating < 1 || rating > 5 {
		return nil, ErrInvalidRating
	}

	// Verify purchase history to comply with security requirements.
	purchased, err := s.reviewRepo.HasPurchased(ctx, userID, productID)
	if err != nil {
		return nil, err
	}
	if !purchased {
		return nil, ErrNotPurchased
	}

	rev := &domain.Review{
		ProductID: productID,
		UserID:    &userID,
		Rating:    rating,
		Title:     title,
		Body:      body,
		IsHidden:  false,
	}

	err = s.reviewRepo.Create(ctx, rev)
	if err != nil {
		return nil, err
	}

	observability.ReviewsWrittenTotal.Inc()
	observability.ReviewRatingsSum.Add(float64(rating))

	return rev, nil
}

// GetProductReviews loads active reviews sorted by either helpfulness or newest.
func (s *ReviewService) GetProductReviews(ctx context.Context, productID string, sort string) ([]domain.Review, error) {
	if sort != "newest" {
		sort = "helpfulness"
	}
	return s.reviewRepo.ListByProductID(ctx, productID, sort)
}

// VoteReview registers or flips a user's helpfulness feedback on a review.
func (s *ReviewService) VoteReview(ctx context.Context, userID string, reviewID string, isHelpful bool) (*domain.ReviewVote, error) {
	vote := &domain.ReviewVote{
		ReviewID:  reviewID,
		UserID:    userID,
		IsHelpful: isHelpful,
	}

	err := s.reviewRepo.Vote(ctx, vote)
	if err != nil {
		return nil, err
	}

	voteType := "unhelpful"
	if isHelpful {
		voteType = "helpful"
	}
	observability.ReviewVotesTotal.WithLabelValues(voteType).Inc()

	return vote, nil
}
