package tests

import (
	"bytes"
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

func TestAdmin_UserManagement(t *testing.T) {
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
		t.Skipf("Skipping user management tests: database connection failed: %v", err)
	}
	defer pool.Close()

	// Clear test users
	if _, err := pool.Exec(ctx, "DELETE FROM users WHERE email IN ('target_user@example.com', 'admin_mgr@example.com')"); err != nil {
		t.Fatalf("failed to clear test users: %v", err)
	}

	// Instantiate Router
	router := apphttp.NewRouter(cfg, pool)

	// Helper to generate token
	generateToken := func(userID, role string) string {
		claims := jwt.MapClaims{
			"sub":  userID,
			"role": role,
			"mfa":  true,
			"iat":  time.Now().Unix(),
			"exp":  time.Now().Add(15 * time.Minute).Unix(),
			"jti":  uuid.New().String(),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		str, _ := token.SignedString([]byte(cfg.JWTAccessSecret))
		return str
	}

	userRepo := repo.NewUserRepo(pool)

	// Create admin and target user
	adminID, err := userRepo.Create(ctx, "admin_mgr@example.com", nil, "admin")
	if err != nil {
		t.Fatalf("failed to create admin: %v", err)
	}
	adminToken := generateToken(adminID, "admin")

	targetID, err := userRepo.Create(ctx, "target_user@example.com", nil, "user")
	if err != nil {
		t.Fatalf("failed to create target user: %v", err)
	}
	targetToken := generateToken(targetID, "user")

	t.Run("Update User - Email, Role, and Lock Status", func(t *testing.T) {
		body := map[string]any{
			"email":     "target_user_new@example.com",
			"role":      "support",
			"is_locked": true,
		}
		bodyBytes, _ := json.Marshal(body)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("PUT", "/api/v1/admin/users/"+targetID, bytes.NewBuffer(bodyBytes))
		req.Header.Set("Authorization", "Bearer "+adminToken)
		req.Header.Set("Content-Type", "application/json")

		router.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d. Body: %s", w.Code, w.Body.String())
		}

		// Verify database state
		updatedUser, err := userRepo.GetByID(ctx, targetID)
		if err != nil {
			t.Fatalf("failed to retrieve updated user: %v", err)
		}
		if updatedUser.Email != "target_user_new@example.com" {
			t.Errorf("expected updated email 'target_user_new@example.com', got '%s'", updatedUser.Email)
		}
		if updatedUser.Role != "support" {
			t.Errorf("expected updated role 'support', got '%s'", updatedUser.Role)
		}
		if !updatedUser.IsLocked {
			t.Errorf("expected user to be locked")
		}
	})

	t.Run("Access Blocked for Locked User", func(t *testing.T) {
		// Attempting request with target user's active token
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/me", nil)
		req.Header.Set("Authorization", "Bearer "+targetToken)

		router.ServeHTTP(w, req)
		// Should return 401 Unauthorized because the user was locked in the previous test step
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 Unauthorized for locked user, got %d", w.Code)
		}
	})

	t.Run("Delete User", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("DELETE", "/api/v1/admin/users/"+targetID, nil)
		req.Header.Set("Authorization", "Bearer "+adminToken)

		router.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}

		// Verify user is gone
		_, err := userRepo.GetByID(ctx, targetID)
		if err != domain.ErrNotFound {
			t.Errorf("expected ErrNotFound, got: %v", err)
		}
	})

	// Clean up
	_, _ = pool.Exec(ctx, "DELETE FROM users WHERE email IN ('target_user_new@example.com', 'admin_mgr@example.com')")
}
