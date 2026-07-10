package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"ecommerce/internal/config"
	"ecommerce/internal/db"
	"ecommerce/internal/domain"
	apphttp "ecommerce/internal/http"
	"ecommerce/internal/repo"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestAdmin_ListReviews(t *testing.T) {
	ctx := context.Background()

	cfg := config.Config{
		DBHost:            getEnv("DB_HOST", "localhost"),
		DBName:            getEnv("POSTGRES_DB", "app"),
		DBUser:            getEnv("POSTGRES_USER", "app"),
		DBPassword:        getEnv("POSTGRES_PASSWORD", "app"),
		DBPort:            getEnv("POSTGRES_PORT", "5432"),
		DBSSLMode:         "disable",
		JWTAccessSecret:   "test-access-secret-key-12345",
		JWTRefreshSecret:  "test-refresh-secret-key-12345",
		WebOrigin:         "http://localhost:3000",
		GoogleRedirectURL: "http://localhost:8080/api/v1/auth/google/callback",
	}

	pool, err := db.NewPostgresPool(ctx, cfg)
	if err != nil {
		t.Skipf("Skipping admin reviews test: database connection failed: %v", err)
	}
	defer pool.Close()

	// Cleanup test users and reviews
	_, _ = pool.Exec(ctx, "DELETE FROM reviews WHERE title = 'Test Admin Review'")
	_, _ = pool.Exec(ctx, "DELETE FROM users WHERE email = 'admin_reviews@example.com'")

	router := apphttp.NewRouter(cfg, pool)

	generateToken := func(userID, role string, mfa bool) string {
		claims := jwt.MapClaims{
			"sub":  userID,
			"role": role,
			"mfa":  mfa,
			"iat":  time.Now().Unix(),
			"exp":  time.Now().Add(15 * time.Minute).Unix(),
			"jti":  uuid.New().String(),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		str, _ := token.SignedString([]byte(cfg.JWTAccessSecret))
		return str
	}

	userRepo := repo.NewUserRepo(pool)
	adminID, err := userRepo.Create(ctx, "admin_reviews@example.com", nil, "admin")
	if err != nil {
		t.Fatalf("failed to create admin: %v", err)
	}

	adminToken := generateToken(adminID, "admin", true)

	// Fetch a real product to attach review to
	var productID string
	err = pool.QueryRow(ctx, "SELECT id FROM products LIMIT 1").Scan(&productID)
	if err != nil {
		t.Fatalf("Failed to fetch a product for reviews test: %v", err)
	}

	// Insert test review
	_, err = pool.Exec(ctx, `
		INSERT INTO reviews (id, product_id, user_id, rating, title, body, is_hidden, created_at)
		VALUES (gen_random_uuid(), $1, $2, 5, 'Test Admin Review', 'Awesome product!', false, now())
	`, productID, adminID)
	if err != nil {
		t.Fatalf("Failed to insert test review: %v", err)
	}

	defer func() {
		_, _ = pool.Exec(ctx, "DELETE FROM reviews WHERE title = 'Test Admin Review'")
		_, _ = pool.Exec(ctx, "DELETE FROM users WHERE email = 'admin_reviews@example.com'")
	}()

	t.Run("Authorized Admin Listing Reviews", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/admin/reviews", nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)

		router.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d. Body: %s", w.Code, w.Body.String())
		}

		var reviews []domain.Review
		err := json.Unmarshal(w.Body.Bytes(), &reviews)
		if err != nil {
			t.Fatalf("failed to parse response body: %v", err)
		}

		found := false
		for _, r := range reviews {
			if r.Title == "Test Admin Review" {
				found = true
				if r.UserEmail != "admin_reviews@example.com" {
					t.Errorf("expected user email 'admin_reviews@example.com', got '%s'", r.UserEmail)
				}
				break
			}
		}

		if !found {
			t.Errorf("did not find the test review in the admin listing")
		}
	})

	t.Run("Unauthorized Listing Reviews", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/admin/reviews", nil)
		// No authorization header

		router.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", w.Code)
		}
	})
}

func TestAdmin_DeleteReview(t *testing.T) {
	ctx := context.Background()

	cfg := config.Config{
		DBHost:            getEnv("DB_HOST", "localhost"),
		DBName:            getEnv("POSTGRES_DB", "app"),
		DBUser:            getEnv("POSTGRES_USER", "app"),
		DBPassword:        getEnv("POSTGRES_PASSWORD", "app"),
		DBPort:            getEnv("POSTGRES_PORT", "5432"),
		DBSSLMode:         "disable",
		JWTAccessSecret:   "test-access-secret-key-12345",
		JWTRefreshSecret:  "test-refresh-secret-key-12345",
		WebOrigin:         "http://localhost:3000",
		GoogleRedirectURL: "http://localhost:8080/api/v1/auth/google/callback",
	}

	pool, err := db.NewPostgresPool(ctx, cfg)
	if err != nil {
		t.Skipf("Skipping admin delete review test: database connection failed: %v", err)
	}
	defer pool.Close()

	// Cleanup test users and reviews
	_, _ = pool.Exec(ctx, "DELETE FROM reviews WHERE title = 'Test Delete Review'")
	_, _ = pool.Exec(ctx, "DELETE FROM users WHERE email = 'admin_delete_reviews@example.com'")

	router := apphttp.NewRouter(cfg, pool)

	generateToken := func(userID, role string, mfa bool) string {
		claims := jwt.MapClaims{
			"sub":  userID,
			"role": role,
			"mfa":  mfa,
			"iat":  time.Now().Unix(),
			"exp":  time.Now().Add(15 * time.Minute).Unix(),
			"jti":  uuid.New().String(),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		str, _ := token.SignedString([]byte(cfg.JWTAccessSecret))
		return str
	}

	userRepo := repo.NewUserRepo(pool)
	adminID, err := userRepo.Create(ctx, "admin_delete_reviews@example.com", nil, "admin")
	if err != nil {
		t.Fatalf("failed to create admin: %v", err)
	}

	adminToken := generateToken(adminID, "admin", true)

	// Fetch a real product to attach review to
	var productID string
	err = pool.QueryRow(ctx, "SELECT id FROM products LIMIT 1").Scan(&productID)
	if err != nil {
		t.Fatalf("Failed to fetch a product for reviews test: %v", err)
	}

	// Insert test review and return its ID
	var reviewID string
	err = pool.QueryRow(ctx, `
		INSERT INTO reviews (id, product_id, user_id, rating, title, body, is_hidden, created_at)
		VALUES (gen_random_uuid(), $1, $2, 5, 'Test Delete Review', 'To be deleted!', false, now())
		RETURNING id
	`, productID, adminID).Scan(&reviewID)
	if err != nil {
		t.Fatalf("Failed to insert test review: %v", err)
	}

	defer func() {
		_, _ = pool.Exec(ctx, "DELETE FROM reviews WHERE title = 'Test Delete Review'")
		_, _ = pool.Exec(ctx, "DELETE FROM users WHERE email = 'admin_delete_reviews@example.com'")
	}()

	t.Run("Unauthorized Deletion Reject", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("DELETE", "/api/v1/admin/reviews/"+reviewID, nil)
		// No authorization header

		router.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", w.Code)
		}
	})

	t.Run("Authorized Admin Deletes Review", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("DELETE", "/api/v1/admin/reviews/"+reviewID, nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)

		router.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d. Body: %s", w.Code, w.Body.String())
		}

		// Verify deletion from db
		var count int
		err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM reviews WHERE id = $1", reviewID).Scan(&count)
		if err != nil {
			t.Fatalf("database error: %v", err)
		}
		if count != 0 {
			t.Errorf("expected review count 0, got %d", count)
		}
	})

	t.Run("Delete Non-Existent Review returns 404", func(t *testing.T) {
		nonExistentID := uuid.New().String()
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("DELETE", "/api/v1/admin/reviews/"+nonExistentID, nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)

		router.ServeHTTP(w, req)
		if w.Code != http.StatusNotFound {
			t.Errorf("expected 404, got %d", w.Code)
		}
	})
}
