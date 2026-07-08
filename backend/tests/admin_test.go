package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ecommerce/internal/config"
	"ecommerce/internal/db"
	"ecommerce/internal/domain"
	apphttp "ecommerce/internal/http"
	"ecommerce/internal/repo"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)


func TestAdmin_RBAC_And_AuditLogging(t *testing.T) {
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
		t.Skipf("Skipping admin tests: database connection failed: %v", err)
	}
	defer pool.Close()

	// Clear state for testing
	if _, err := pool.Exec(ctx, "DELETE FROM admin_audit_logs"); err != nil {
		t.Fatalf("failed to clear admin_audit_logs: %v", err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM products WHERE name LIKE 'Admin test%' OR name LIKE 'Bulk %' OR name LIKE 'CSV %'"); err != nil {
		t.Fatalf("failed to clear products: %v", err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM categories WHERE name LIKE 'Admin test%'"); err != nil {
		t.Fatalf("failed to clear categories: %v", err)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM users WHERE email IN ('admin_mfa@example.com', 'admin_no_mfa@example.com', 'user@example.com')"); err != nil {
		t.Fatalf("failed to clear users: %v", err)
	}

	// Instantiate Router
	router := apphttp.NewRouter(cfg, pool)

	// Helper to generate token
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

	// Create test users in DB
	userRepo := repo.NewUserRepo(pool)
	
	// 1. Normal User
	userID, err := userRepo.Create(ctx, "user@example.com", nil, "user")
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}
	userToken := generateToken(userID, "user", false)

	// 2. Admin without 2FA
	adminNoMFAID, err := userRepo.Create(ctx, "admin_no_mfa@example.com", nil, "admin")
	if err != nil {
		t.Fatalf("failed to create admin: %v", err)
	}
	adminNoMFAToken := generateToken(adminNoMFAID, "admin", false)

	// 3. Admin with 2FA
	adminMFAID, err := userRepo.Create(ctx, "admin_mfa@example.com", nil, "admin")
	if err != nil {
		t.Fatalf("failed to create admin: %v", err)
	}
	err = userRepo.UpdateTOTPEnabled(ctx, adminMFAID, true)
	if err != nil {
		t.Fatalf("failed to enable TOTP: %v", err)
	}
	adminMFAToken := generateToken(adminMFAID, "admin", true)

	// --- 1. Test RBAC Rules and 2FA Checks ---

	// Request without authorization header
	t.Run("Blocked - missing Authorization", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/admin/users", nil)
		router.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", w.Code)
		}
	})

	// Request with standard user token (blocked by role validation)
	t.Run("Blocked - normal user role", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/admin/users", nil)
		req.Header.Set("Authorization", "Bearer "+userToken)
		router.ServeHTTP(w, req)
		if w.Code != http.StatusForbidden {
			t.Errorf("expected 403, got %d", w.Code)
		}
		var resp map[string]string
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if resp["error"] != "forbidden: administrator access required" {
			t.Errorf("unexpected error message: %s", resp["error"])
		}
	})

	// Request with admin token lacking MFA verification claim (blocked by 2FA verification check)
	t.Run("Blocked - admin without 2FA", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/admin/users", nil)
		req.Header.Set("Authorization", "Bearer "+adminNoMFAToken)
		router.ServeHTTP(w, req)
		if w.Code != http.StatusForbidden {
			t.Errorf("expected 403, got %d", w.Code)
		}
		var resp map[string]string
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		if !strings.Contains(resp["error"], "2FA setup required") {
			t.Errorf("unexpected error message: %s", resp["error"])
		}
	})

	// Authorized request
	t.Run("Authorized - admin with 2FA", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("GET", "/api/v1/admin/users", nil)
		req.Header.Set("Authorization", "Bearer "+adminMFAToken)
		router.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("expected 200, got %d", w.Code)
		}
	})

	// --- 2. Test Admin CRUD & Audit Logging ---
	var productID string

	t.Run("Create Product and Log Audit", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{
			"name":        "Admin test phone",
			"description": "Premium test smartphone",
			"price":       "899.99",
			"stock_qty":   15,
			"brand":       "Testbrand",
			"attributes":  map[string]any{},
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/admin/products", bytes.NewBuffer(body))
		req.Header.Set("Authorization", "Bearer "+adminMFAToken)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Request-Id", "test-req-id-12345")
		req.Header.Set("User-Agent", "GoTest-Agent")
		
		router.ServeHTTP(w, req)
		if w.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d. Body: %s", w.Code, w.Body.String())
		}

		var created map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &created)
		productID = created["id"].(string)

		// Assert database audit log exists
		var action, targetType, clientIP, userAgent, requestID string
		var targetID string
		var before, after []byte
		err := pool.QueryRow(ctx, `
			SELECT action, target_type, target_id, before, after, client_ip, user_agent, request_id
			FROM admin_audit_logs
			LIMIT 1
		`).Scan(&action, &targetType, &targetID, &before, &after, &clientIP, &userAgent, &requestID)

		if err != nil {
			t.Fatalf("failed to query audit log: %v", err)
		}

		if action != "product.create" || targetType != "product" || targetID != productID {
			t.Errorf("unexpected audit log values: action=%s, target_type=%s, target_id=%s", action, targetType, targetID)
		}

		if userAgent != "GoTest-Agent" || requestID != "test-req-id-12345" {
			t.Errorf("unexpected audit log metadata: ip=%s, ua=%s, rid=%s", clientIP, userAgent, requestID)
		}

		if before != nil {
			t.Errorf("expected before field to be null on create")
		}

		if after == nil {
			t.Errorf("expected after field to hold state snapshot")
		}
	})

	t.Run("Update Product and Log Audit", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{
			"name":        "Admin test phone - UPDATED",
			"description": "Premium test smartphone",
			"price":       "949.99",
			"stock_qty":   20,
			"brand":       "Testbrand",
			"attributes":  map[string]any{},
		})

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("PUT", "/api/v1/admin/products/"+productID, bytes.NewBuffer(body))
		req.Header.Set("Authorization", "Bearer "+adminMFAToken)
		req.Header.Set("Content-Type", "application/json")
		
		router.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}

		// Verify audit log has the update event
		var count int
		_ = pool.QueryRow(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action = 'product.update'").Scan(&count)
		if count != 1 {
			t.Errorf("expected 1 product.update audit log record, got %d", count)
		}
	})

	t.Run("Bulk Upload JSON products", func(t *testing.T) {
		jsonContent := `[
			{"name": "Bulk 1", "description": "Desc 1", "price": "10.00", "stock_qty": 5},
			{"name": "Bulk 2", "description": "Desc 2", "price": "20.00", "stock_qty": 10}
		]`

		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw, _ := mw.CreateFormFile("file", "products.json")
		_, _ = fw.Write([]byte(jsonContent))
		_ = mw.Close()

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/admin/products/upload", &buf)
		req.Header.Set("Authorization", "Bearer "+adminMFAToken)
		req.Header.Set("Content-Type", mw.FormDataContentType())

		router.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d. Body: %s", w.Code, w.Body.String())
		}

		// Verify BULK_UPLOAD audit log was saved
		var action string
		err := pool.QueryRow(ctx, "SELECT action FROM admin_audit_logs WHERE action = 'BULK_UPLOAD'").Scan(&action)
		if err != nil {
			t.Fatalf("failed to find BULK_UPLOAD audit log: %v", err)
		}

		// Verify products were added
		var count int
		_ = pool.QueryRow(ctx, "SELECT COUNT(*) FROM products WHERE name LIKE 'Bulk %'").Scan(&count)
		if count != 2 {
			t.Errorf("expected 2 bulk products, got %d", count)
		}
	})

	t.Run("Bulk Upload CSV products", func(t *testing.T) {
		csvContent := "name,description,price,stock_qty,brand\nCSV 1,Desc 1,15.50,4,BrandX\nCSV 2,Desc 2,30.00,8,BrandY\n"

		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw, _ := mw.CreateFormFile("file", "products.csv")
		_, _ = fw.Write([]byte(csvContent))
		_ = mw.Close()

		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/v1/admin/products/upload", &buf)
		req.Header.Set("Authorization", "Bearer "+adminMFAToken)
		req.Header.Set("Content-Type", mw.FormDataContentType())

		router.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d. Body: %s", w.Code, w.Body.String())
		}

		// Verify CSV products were added
		var count int
		_ = pool.QueryRow(ctx, "SELECT COUNT(*) FROM products WHERE name LIKE 'CSV %'").Scan(&count)
		if count != 2 {
			t.Errorf("expected 2 CSV products, got %d", count)
		}
	})

	t.Run("Delete Product and Log Audit", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("DELETE", "/api/v1/admin/products/"+productID, nil)
		req.Header.Set("Authorization", "Bearer "+adminMFAToken)

		router.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}

		// Verify product is deleted from catalog
		var p domain.Product
		err := pool.QueryRow(ctx, "SELECT name FROM products WHERE id = $1", productID).Scan(&p.Name)
		if err != pgx.ErrNoRows {
			t.Errorf("expected ErrNoRows, got error %v", err)
		}

		// Verify audit log has delete event
		var count int
		_ = pool.QueryRow(ctx, "SELECT COUNT(*) FROM admin_audit_logs WHERE action = 'product.delete'").Scan(&count)
		if count != 1 {
			t.Errorf("expected 1 product.delete audit log record, got %d", count)
		}
	})
}
