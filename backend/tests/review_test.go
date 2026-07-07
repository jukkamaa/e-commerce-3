package tests

import (
	"context"
	"testing"

	"ecommerce/internal/config"
	"ecommerce/internal/db"
	"ecommerce/internal/repo"
	"ecommerce/internal/service"
)

func TestReview_FullFlow(t *testing.T) {
	ctx := context.Background()

	cfg := config.Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBName:     getEnv("POSTGRES_DB", "app"),
		DBUser:     getEnv("POSTGRES_USER", "app"),
		DBPassword: getEnv("POSTGRES_PASSWORD", "app"),
		DBPort:     getEnv("POSTGRES_PORT", "5432"),
		DBSSLMode:  "disable",
	}

	pool, err := db.NewPostgresPool(ctx, cfg)
	if err != nil {
		t.Skipf("Skipping integration test: %v", err)
	}
	defer pool.Close()

	// Repos & Services
	r := repo.NewReviewRepo(pool)
	svc := service.NewReviewService(r)

	// Clean up reviews and test data
	_, _ = pool.Exec(ctx, "DELETE FROM reviews")
	_, _ = pool.Exec(ctx, "DELETE FROM order_items")
	_, _ = pool.Exec(ctx, "DELETE FROM orders")
	_, _ = pool.Exec(ctx, "DELETE FROM users WHERE email = 'reviewtest@example.com'")
	_, _ = pool.Exec(ctx, "DELETE FROM users WHERE email = 'reviewer2@example.com'")

	// Setup a product
	var productID string
	err = pool.QueryRow(ctx, "SELECT id FROM products LIMIT 1").Scan(&productID)
	if err != nil {
		t.Fatalf("Failed to fetch product from DB: %v", err)
	}

	// Setup user
	var userID string
	err = pool.QueryRow(ctx, `
		INSERT INTO users (id, email, password_hash, role, is_email_verified, totp_enabled)
		VALUES (gen_random_uuid(), 'reviewtest@example.com', 'hash', 'user', true, false)
		RETURNING id
	`).Scan(&userID)
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}
	defer pool.Exec(ctx, "DELETE FROM users WHERE id = $1", userID)

	// Verify purchase check initially fails (not purchased yet)
	hasPurchased, err := r.HasPurchased(ctx, userID, productID)
	if err != nil {
		t.Fatalf("HasPurchased check failed: %v", err)
	}
	if hasPurchased {
		t.Errorf("Expected HasPurchased to be false for non-ordered product")
	}

	// Submitting review without purchase should fail
	_, err = svc.SubmitReview(ctx, userID, productID, 5, "Nice", "I love it")
	if err == nil {
		t.Error("Expected error submitting review without purchase, got nil")
	}

		// Let's create an order for this user containing the product with paid status
	var orderID string
	err = pool.QueryRow(ctx, `
		INSERT INTO orders (id, user_id, status, currency, subtotal, shipping_total, tax_total, grand_total, created_at, updated_at)
		VALUES (gen_random_uuid(), $1, 'PAID', 'EUR', 10.0, 0.0, 0.0, 10.0, now(), now())
		RETURNING id
	`, userID).Scan(&orderID)
	if err != nil {
		t.Fatalf("Failed to create test order: %v", err)
	}
	defer pool.Exec(ctx, "DELETE FROM orders WHERE id = $1", orderID)

	_, err = pool.Exec(ctx, `
		INSERT INTO order_items (id, order_id, product_id, qty, unit_price, created_at)
		VALUES (gen_random_uuid(), $1, $2, 1, 10.0, now())
	`, orderID, productID)
	if err != nil {
		t.Fatalf("Failed to create test order item: %v", err)
	}
	defer pool.Exec(ctx, "DELETE FROM order_items WHERE order_id = $1", orderID)

	// Verify purchase check now passes
	hasPurchased, err = r.HasPurchased(ctx, userID, productID)
	if err != nil {
		t.Fatalf("HasPurchased check failed: %v", err)
	}
	if !hasPurchased {
		t.Errorf("Expected HasPurchased to be true after ordering")
	}

	// Submit review with invalid rating should fail
	_, err = svc.SubmitReview(ctx, userID, productID, 6, "Nice", "I love it")
	if err == nil {
		t.Error("Expected error submitting review with rating 6, got nil")
	}

	// Submit review successfully
	rev, err := svc.SubmitReview(ctx, userID, productID, 4, "Good product", "Quite decent laptop")
	if err != nil {
		t.Fatalf("SubmitReview failed: %v", err)
	}
	if rev.Rating != 4 || rev.Title != "Good product" || rev.Body != "Quite decent laptop" {
		t.Errorf("Review fields mismatch: %+v", rev)
	}

	// Retrieve reviews list
	reviews, err := svc.GetProductReviews(ctx, productID, "newest")
	if err != nil {
		t.Fatalf("GetProductReviews failed: %v", err)
	}
	if len(reviews) != 1 {
		t.Fatalf("Expected 1 review, got %d", len(reviews))
	}
	if reviews[0].UserEmail != "reviewtest@example.com" {
		t.Errorf("Expected user email to be reviewtest@example.com, got %s", reviews[0].UserEmail)
	}

	// Add another user to vote helpfulness
	var voterID string
	err = pool.QueryRow(ctx, `
		INSERT INTO users (id, email, password_hash, role, is_email_verified, totp_enabled)
		VALUES (gen_random_uuid(), 'reviewer2@example.com', 'hash', 'user', true, false)
		RETURNING id
	`).Scan(&voterID)
	if err != nil {
		t.Fatalf("Failed to create voter user: %v", err)
	}
	defer pool.Exec(ctx, "DELETE FROM users WHERE id = $1", voterID)

	// Vote on the review
	vote, err := svc.VoteReview(ctx, voterID, rev.ID, true)
	if err != nil {
		t.Fatalf("VoteReview failed: %v", err)
	}
	if !vote.IsHelpful {
		t.Errorf("Vote status mismatch: %+v", vote)
	}

	// Retrieve reviews list again sorted by helpfulness (default)
	reviewsHelpful, err := svc.GetProductReviews(ctx, productID, "helpfulness")
	if err != nil {
		t.Fatalf("GetProductReviews sorted by helpfulness failed: %v", err)
	}
	if len(reviewsHelpful) != 1 {
		t.Fatalf("Expected 1 review, got %d", len(reviewsHelpful))
	}
	if reviewsHelpful[0].HelpfulCount != 1 {
		t.Errorf("Expected HelpfulCount to be 1, got %d", reviewsHelpful[0].HelpfulCount)
	}
}
