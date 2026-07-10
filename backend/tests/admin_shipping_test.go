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

func TestAdmin_ShippingMethods_CRUD(t *testing.T) {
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
		t.Skipf("Skipping shipping admin tests: database connection failed: %v", err)
	}
	defer pool.Close()

	// Clear test shipping methods
	if _, err := pool.Exec(ctx, "DELETE FROM shipping_methods WHERE name LIKE 'Admin Shipping Test%'"); err != nil {
		t.Fatalf("failed to clear test shipping methods: %v", err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM users WHERE email = 'shipping_admin@example.com'"); err != nil {
		t.Fatalf("failed to clear users: %v", err)
	}

	router := apphttp.NewRouter(cfg, pool)

	generateToken := func(userID, role string) string {
		claims := jwt.MapClaims{
			"sub":  userID,
			"role": role,
			"mfa":  true, // Admin endpoints require 2FA verified
			"iat":  time.Now().Unix(),
			"exp":  time.Now().Add(15 * time.Minute).Unix(),
			"jti":  uuid.New().String(),
		}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		str, _ := token.SignedString([]byte(cfg.JWTAccessSecret))
		return str
	}

	userRepo := repo.NewUserRepo(pool)
	adminID, err := userRepo.Create(ctx, "shipping_admin@example.com", nil, "admin")
	if err != nil {
		t.Fatalf("failed to create admin: %v", err)
	}
	adminToken := generateToken(adminID, "admin")

	// 1. Create a Shipping Method
	newMethod := domain.ShippingMethod{
		Name:          "Admin Shipping Test Fast",
		Price:         "9.99",
		EstimatedDays: 2,
		Active:        true,
	}
	body, _ := json.Marshal(newMethod)
	req, _ := http.NewRequest("POST", "/api/v1/admin/shipping-methods", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("Expected status 201 Created, got %d, body: %s", w.Code, w.Body.String())
	}

	var created domain.ShippingMethod
	_ = json.NewDecoder(w.Body).Decode(&created)
	if created.ID == "" || created.Name != newMethod.Name || created.Price != newMethod.Price || created.EstimatedDays != newMethod.EstimatedDays {
		t.Fatalf("Mismatch in created shipping method, got: %+v", created)
	}

	// 2. Validate price validation
	invalidMethod := domain.ShippingMethod{
		Name:          "Admin Shipping Test Invalid",
		Price:         "-4.50",
		EstimatedDays: 2,
		Active:        true,
	}
	bodyInvalid, _ := json.Marshal(invalidMethod)
	req, _ = http.NewRequest("POST", "/api/v1/admin/shipping-methods", bytes.NewBuffer(bodyInvalid))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("Expected status 400 Bad Request for negative price, got %d", w.Code)
	}

	// 3. List shipping methods
	req, _ = http.NewRequest("GET", "/api/v1/admin/shipping-methods", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200 OK, got %d", w.Code)
	}
	var methods []domain.ShippingMethod
	_ = json.NewDecoder(w.Body).Decode(&methods)
	found := false
	for _, m := range methods {
		if m.ID == created.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("Created shipping method not found in list")
	}

	// 4. Update the shipping method
	created.Price = "14.99"
	created.EstimatedDays = 3
	bodyUpdate, _ := json.Marshal(created)
	req, _ = http.NewRequest("PUT", "/api/v1/admin/shipping-methods/"+created.ID, bytes.NewBuffer(bodyUpdate))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200 OK, got %d, body: %s", w.Code, w.Body.String())
	}

	// 5. Delete shipping method
	req, _ = http.NewRequest("DELETE", "/api/v1/admin/shipping-methods/"+created.ID, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200 OK, got %d", w.Code)
	}

	// Verify deletion
	req, _ = http.NewRequest("GET", "/api/v1/admin/shipping-methods", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	_ = json.NewDecoder(w.Body).Decode(&methods)
	for _, m := range methods {
		if m.ID == created.ID {
			t.Fatalf("Shipping method was not deleted")
		}
	}
}
