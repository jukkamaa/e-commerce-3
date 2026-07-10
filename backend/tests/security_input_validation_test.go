package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ecommerce/internal/config"
	"ecommerce/internal/db"
	"ecommerce/internal/domain"
	apphttp "ecommerce/internal/http"
	"ecommerce/internal/http/middleware"
	"ecommerce/internal/repo"
	"ecommerce/internal/service"
	"github.com/gin-gonic/gin"
)

func TestSecurity_InputValidation(t *testing.T) {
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
		t.Skipf("Skipping security test: database connection failed: %v", err)
	}
	defer pool.Close()

	// 1. SQL Injection Test on Repo Search Filter
	t.Run("SQL Injection on Search Query", func(t *testing.T) {
		r := repo.NewProductRepo(pool)

		// A query that attempts SQL injection
		sqlInjectionQuery := "'; SELECT * FROM users; --"
		filter := domain.ProductFilter{
			Query: sqlInjectionQuery,
		}

		products, err := r.List(ctx, filter)
		if err != nil {
			t.Fatalf("Unexpected error: DB failed to execute parameterized query safely: %v", err)
		}

		// Since pgx uses parameterized queries, it should escape the input.
		// It will literally search for the string and find nothing.
		if len(products) > 0 {
			t.Errorf("Expected 0 results for injection query, got %d. Parameterized query failed to escape.", len(products))
		}
	})

	// 2. Input Validation Rejection on Auth Register (Malformed Email)
	t.Run("Malformed Email rejection in Auth Register", func(t *testing.T) {
		router := apphttp.NewRouter(cfg, pool)

		w := httptest.NewRecorder()
		// Try to register with an email that is clearly malformed (missing dot, spaces, or script tag with spaces)
		body, _ := json.Marshal(map[string]string{
			"email":    "<script> alert('XSS') </script>@domain.com",
			"password": "SecurePassword123!",
		})

		req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400 for malformed email, got %d", w.Code)
		}
	})

	// 3. Weak Password Rejection in Auth Register
	t.Run("Weak Password rejection in Auth Register", func(t *testing.T) {
		router := apphttp.NewRouter(cfg, pool)

		w := httptest.NewRecorder()
		body, _ := json.Marshal(map[string]string{
			"email":    "validemail@example.com",
			"password": "weak",
		})

		req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400 for weak password, got %d", w.Code)
		}
	})

	// 4. Rate Limiting Test
	t.Run("Rate Limiting Enforces HTTP 429", func(t *testing.T) {
		r := gin.New()
		limiter := middleware.NewIPRateLimiter(1, 1)
		r.Use(middleware.RateLimitMiddleware(limiter))
		r.GET("/test-rl", func(c *gin.Context) {
			c.Status(http.StatusOK)
		})

		// First request - should be 200 OK
		w1 := httptest.NewRecorder()
		req1, _ := http.NewRequest("GET", "/test-rl", nil)
		r.ServeHTTP(w1, req1)
		if w1.Code != http.StatusOK {
			t.Errorf("Expected status 200 for first request, got %d", w1.Code)
		}

		// Second request - should be 429 Too Many Requests
		w2 := httptest.NewRecorder()
		req2, _ := http.NewRequest("GET", "/test-rl", nil)
		r.ServeHTTP(w2, req2)
		if w2.Code != http.StatusTooManyRequests {
			t.Errorf("Expected status 429 for second request, got %d", w2.Code)
		}
	})

	// 5. Product Semantic Validation Test
	t.Run("Product Semantic Validation", func(t *testing.T) {
		adminRepo := repo.NewAdminRepo(pool)
		productRepo := repo.NewProductRepo(pool)
		categoryRepo := repo.NewCategoryRepo(pool)
		userRepo := repo.NewUserRepo(pool)
		orderRepo := repo.NewOrderRepo(pool, []byte("this-is-a-32-byte-encryption-key"))
		reviewRepo := repo.NewReviewRepo(pool)

		shippingRepo := repo.NewShippingRepo(pool)
		adminSvc := service.NewAdminService(adminRepo, productRepo, categoryRepo, userRepo, orderRepo, reviewRepo, shippingRepo, nil)

		adminUserID := "test-admin-id"

		// Negative price validation
		p1 := &domain.Product{Name: "Neg Price", Price: "-5.00", StockQty: 10}
		if err := adminSvc.CreateProduct(ctx, adminUserID, p1); err == nil {
			t.Error("Expected error for negative price product, got nil")
		}

		// Zero price validation
		p2 := &domain.Product{Name: "Zero Price", Price: "0.00", StockQty: 10}
		if err := adminSvc.CreateProduct(ctx, adminUserID, p2); err == nil {
			t.Error("Expected error for zero price product, got nil")
		}

		// Negative stock quantity validation
		p3 := &domain.Product{Name: "Neg Stock", Price: "15.00", StockQty: -1}
		if err := adminSvc.CreateProduct(ctx, adminUserID, p3); err == nil {
			t.Error("Expected error for negative stock product, got nil")
		}

		// Non-existent category ID validation
		invalidCat := "00000000-0000-0000-0000-000000000000"
		p4 := &domain.Product{Name: "Invalid Category", Price: "15.00", StockQty: 10, CategoryID: &invalidCat}
		if err := adminSvc.CreateProduct(ctx, adminUserID, p4); err == nil {
			t.Error("Expected error for invalid category ID product, got nil")
		}
	})

	// 6. Checkout Input Validation Test (Syntactic Checks)
	t.Run("Checkout Input Validation on Email and Addresses", func(t *testing.T) {
		// Mock Stripe backend
		mockBackend := &StripeMockBackend{
			MockStatus: "requires_payment_method",
		}
		testCtx, testPool, router, _, _, shippingMethodID := setupTestRouterAndDBWithMockStripe(t, mockBackend)
		_ = testCtx
		_ = testPool

		// Validate bad email format
		reqBody := map[string]any{
			"email":              "invalidemail",
			"shipping_method_id": shippingMethodID,
			"shipping_address": map[string]any{
				"full_name":   "Jukka H",
				"line1":       "Katu 1",
				"city":        "Helsinki",
				"postal_code": "00100",
				"country":     "FI",
			},
			"billing_address": map[string]any{
				"full_name":   "Jukka H",
				"line1":       "Katu 1",
				"city":        "Helsinki",
				"postal_code": "00100",
				"country":     "FI",
			},
		}

		bodyBytes, _ := json.Marshal(reqBody)
		w1 := httptest.NewRecorder()
		req1, _ := http.NewRequest("POST", "/api/v1/orders", bytes.NewBuffer(bodyBytes))
		req1.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w1, req1)
		if w1.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400 for bad email, got %d. Body: %s", w1.Code, w1.Body.String())
		}

		// Validate bad shipping postal code format
		reqBody["email"] = "valid@example.com"
		reqBody["shipping_address"].(map[string]any)["postal_code"] = "invalidpostalcode"
		bodyBytes, _ = json.Marshal(reqBody)
		w2 := httptest.NewRecorder()
		req2, _ := http.NewRequest("POST", "/api/v1/orders", bytes.NewBuffer(bodyBytes))
		req2.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w2, req2)
		if w2.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400 for bad shipping postal code, got %d. Body: %s", w2.Code, w2.Body.String())
		}
	})
}
