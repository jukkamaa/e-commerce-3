package repo

import (
	"context"
	"errors"
	"fmt"

	"ecommerce/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ReviewRepo implements review storage operations in PostgreSQL.
type ReviewRepo struct {
	pool *pgxpool.Pool
}

// NewReviewRepo constructs a new ReviewRepo.
func NewReviewRepo(pool *pgxpool.Pool) *ReviewRepo {
	return &ReviewRepo{pool: pool}
}

// Create inserts a new review into the database.
func (r *ReviewRepo) Create(ctx context.Context, rev *domain.Review) error {
	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO reviews (product_id, user_id, rating, title, body, is_hidden, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, now())
		RETURNING id, created_at
	`, rev.ProductID, rev.UserID, rev.Rating, rev.Title, rev.Body, rev.IsHidden).Scan(&id, &rev.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to create review: %w", err)
	}

	rev.ID = id
	return nil
}

// ListByProductID retrieves public reviews for a product with dynamic helpfulness counts and user details.
func (r *ReviewRepo) ListByProductID(ctx context.Context, productID string, sort string) ([]domain.Review, error) {
	query := `
		SELECT 
			r.id, r.product_id, r.user_id, COALESCE(u.email, 'anonymous') as user_email, 
			r.rating, COALESCE(r.title, '') as title, COALESCE(r.body, '') as body, r.is_hidden,
			r.created_at,
			(SELECT COUNT(*) FROM review_votes rv WHERE rv.review_id = r.id AND rv.is_helpful = true) as helpful_count
		FROM reviews r
		LEFT JOIN users u ON r.user_id = u.id
		WHERE r.product_id = $1 AND r.is_hidden = false
	`

	if sort == "newest" {
		query += " ORDER BY r.created_at DESC"
	} else {
		// Default to helpfulness
		query += " ORDER BY helpful_count DESC, r.created_at DESC"
	}

	rows, err := r.pool.Query(ctx, query, productID)
	if err != nil {
		return nil, fmt.Errorf("failed to query reviews: %w", err)
	}
	defer rows.Close()

	var reviews []domain.Review
	for rows.Next() {
		var rev domain.Review
		err := rows.Scan(
			&rev.ID, &rev.ProductID, &rev.UserID, &rev.UserEmail,
			&rev.Rating, &rev.Title, &rev.Body, &rev.IsHidden,
			&rev.CreatedAt, &rev.HelpfulCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan review: %w", err)
		}
		reviews = append(reviews, rev)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return reviews, nil
}

// HasPurchased returns true if the user has a paid or completed order containing the specified product.
func (r *ReviewRepo) HasPurchased(ctx context.Context, userID string, productID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM orders o
			JOIN order_items oi ON o.id = oi.order_id
			WHERE o.user_id = $1 AND oi.product_id = $2 
			  AND o.status IN ('PAID', 'PROCESSING', 'SHIPPED', 'DELIVERED')
		)
	`, userID, productID).Scan(&exists)

	if err != nil {
		return false, fmt.Errorf("failed to check user purchase history: %w", err)
	}

	return exists, nil
}

// Vote updates or inserts a user's helpfulness vote on a review.
func (r *ReviewRepo) Vote(ctx context.Context, vote *domain.ReviewVote) error {
	var id string
	// Unique constraint is UNIQUE(review_id, user_id). We do an upsert.
	err := r.pool.QueryRow(ctx, `
		INSERT INTO review_votes (review_id, user_id, is_helpful, created_at)
		VALUES ($1, $2, $3, now())
		ON CONFLICT (review_id, user_id) 
		DO UPDATE SET is_helpful = EXCLUDED.is_helpful, created_at = now()
		RETURNING id, created_at
	`, vote.ReviewID, vote.UserID, vote.IsHelpful).Scan(&id, &vote.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to record review vote: %w", err)
	}

	vote.ID = id
	return nil
}

// GetByID retrieves a single review by UUID.
func (r *ReviewRepo) GetByID(ctx context.Context, id string) (*domain.Review, error) {
	var rev domain.Review
	err := r.pool.QueryRow(ctx, `
		SELECT id, product_id, user_id, rating, COALESCE(title, '') as title, COALESCE(body, '') as body, is_hidden, created_at
		FROM reviews
		WHERE id = $1
	`, id).Scan(&rev.ID, &rev.ProductID, &rev.UserID, &rev.Rating, &rev.Title, &rev.Body, &rev.IsHidden, &rev.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get review: %w", err)
	}
	return &rev, nil
}

// UpdateHidden updates the review visibility status in the database.
func (r *ReviewRepo) UpdateHidden(ctx context.Context, reviewID string, isHidden bool) error {
	res, err := r.pool.Exec(ctx, "UPDATE reviews SET is_hidden = $1 WHERE id = $2", isHidden, reviewID)
	if err != nil {
		return fmt.Errorf("failed to update review visibility: %w", err)
	}
	if res.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// Delete removes a review by UUID.
func (r *ReviewRepo) Delete(ctx context.Context, id string) error {
	res, err := r.pool.Exec(ctx, "DELETE FROM reviews WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete review: %w", err)
	}
	if res.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// ListAll retrieves all reviews in the system, including hidden ones, for administrative moderation.
func (r *ReviewRepo) ListAll(ctx context.Context) ([]domain.Review, error) {
	query := `
		SELECT 
			r.id, r.product_id, r.user_id, COALESCE(u.email, 'anonymous') as user_email, 
			r.rating, COALESCE(r.title, '') as title, COALESCE(r.body, '') as body, r.is_hidden,
			r.created_at,
			(SELECT COUNT(*) FROM review_votes rv WHERE rv.review_id = r.id AND rv.is_helpful = true) as helpful_count
		FROM reviews r
		LEFT JOIN users u ON r.user_id = u.id
		ORDER BY r.created_at DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query all reviews: %w", err)
	}
	defer rows.Close()

	var reviews []domain.Review
	for rows.Next() {
		var rev domain.Review
		err := rows.Scan(
			&rev.ID, &rev.ProductID, &rev.UserID, &rev.UserEmail,
			&rev.Rating, &rev.Title, &rev.Body, &rev.IsHidden,
			&rev.CreatedAt, &rev.HelpfulCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan review: %w", err)
		}
		reviews = append(reviews, rev)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return reviews, nil
}


