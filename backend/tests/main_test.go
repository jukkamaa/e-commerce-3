// Package tests contains the integration test suite for the e-commerce backend.
// TestMain provides global pre/post-clean database sweeps to ensure no test data
// leaks into or persists in the shared Postgres database between or after test runs.
package tests

import (
	"context"
	"fmt"
	"os"
	"testing"

	"ecommerce/internal/config"
	"ecommerce/internal/db"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TestMain is the entry point for the test binary.
// It connects to Postgres, runs a pre-clean sweep, executes the full suite, then
// runs a post-clean sweep. This guarantees the database is free of test rows
// regardless of whether individual tests panicked or were interrupted.
func TestMain(m *testing.M) {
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
		// DB is unreachable — tests that require it will skip themselves.
		// Unit-only tests (util, validation, jwt) still execute.
		fmt.Printf("[TestMain] WARNING: could not connect to DB for cleanup sweep: %v\n", err)
		os.Exit(m.Run())
	}
	defer pool.Close()

	// Pre-clean: delete any stale rows left by previous interrupted runs.
	sweepTestData(ctx, pool)

	// Execute the full test suite.
	code := m.Run()

	// Post-clean: delete rows inserted by this run.
	sweepTestData(ctx, pool)

	os.Exit(code)
}

// sweepTestData deletes all identifiable test rows from the shared database.
// Tables are cleaned in dependency order (children before parents) to honour FK constraints.
// Where the child table has ON DELETE CASCADE, the parent delete is sufficient.
//
// Identification patterns (all safe — real seed data uses different naming):
//   - products:         name LIKE 'Test %' | 'Order Calc %' | '%BrandTest%'
//   - users:            static list of known test email addresses
//   - carts:            cart_token LIKE 'token-%' | 'cart-service-test-%' | 'checkout-success-token-%' | 'order-calc-test-token-%'
//   - shipping_methods: name='Test Shipping' or the static zero-UUID variant
//   - reviews:          user_id IS NULL (seeded by sorting/faceted-search tests)
func sweepTestData(ctx context.Context, pool *pgxpool.Pool) {
	exec := func(sql string) {
		if _, err := pool.Exec(ctx, sql); err != nil {
			fmt.Printf("[TestMain] sweep warning: %v\n", err)
		}
	}

	// 1. Anonymous reviews (user_id IS NULL) — no FK children to worry about.
	exec(`DELETE FROM reviews WHERE user_id IS NULL`)

	// 2. Review votes referencing test users (safe to do before user delete).
	exec(`DELETE FROM review_votes
	      WHERE user_id IN (SELECT id FROM users WHERE email IN (
	        'reviewtest@example.com','reviewer2@example.com',
	        'admin_mfa@example.com','admin_no_mfa@example.com',
	        'user@example.com','cancel-pending@example.com',
	        'cancel-paid@example.com','cancel-shipped@example.com',
	        'retry@example.com','calc-test@example.com',
	        'checkout-success@example.com'
	      ))`)

	// 3. Reviews written by test users.
	exec(`DELETE FROM reviews
	      WHERE user_id IN (SELECT id FROM users WHERE email IN (
	        'reviewtest@example.com','reviewer2@example.com',
	        'admin_mfa@example.com','admin_no_mfa@example.com',
	        'user@example.com','cancel-pending@example.com',
	        'cancel-paid@example.com','cancel-shipped@example.com',
	        'retry@example.com','calc-test@example.com',
	        'checkout-success@example.com'
	      ))`)

	// 4. Orders created by test users or via known guest emails.
	//    Child tables (order_items, order_addresses, payments) all have ON DELETE CASCADE.
	exec(`DELETE FROM orders
	      WHERE user_id IN (SELECT id FROM users WHERE email IN (
	        'cancel-pending@example.com','cancel-paid@example.com',
	        'cancel-shipped@example.com','retry@example.com',
	        'calc-test@example.com','checkout-success@example.com'
	      ))
	      OR guest_email IN (
	        'cancel-pending@example.com','cancel-paid@example.com',
	        'cancel-shipped@example.com','retry@example.com',
	        'calc-test@example.com','checkout-success@example.com'
	      )`)

	// 5. Cart items inside test carts (cart_items has ON DELETE CASCADE from carts,
	//    but we delete items first for safety with non-cascading DB setups).
	exec(`DELETE FROM cart_items
	      WHERE cart_id IN (
	        SELECT id FROM carts
	        WHERE cart_token LIKE 'token-%'
	           OR cart_token LIKE 'cart-service-test-%'
	           OR cart_token LIKE 'checkout-success-token-%'
	           OR cart_token LIKE 'order-calc-test-token-%'
	      )`)

	// 6. Test carts.
	exec(`DELETE FROM carts
	      WHERE cart_token LIKE 'token-%'
	         OR cart_token LIKE 'cart-service-test-%'
	         OR cart_token LIKE 'checkout-success-token-%'
	         OR cart_token LIKE 'order-calc-test-token-%'`)

	// 7a. Admin audit log entries for test users — must be removed before deleting the users.
	exec(`DELETE FROM admin_audit_logs
	      WHERE admin_user_id IN (SELECT id FROM users WHERE email IN (
	        'reviewtest@example.com','reviewer2@example.com',
	        'admin_mfa@example.com','admin_no_mfa@example.com',
	        'user@example.com','cancel-pending@example.com',
	        'cancel-paid@example.com','cancel-shipped@example.com',
	        'retry@example.com','calc-test@example.com',
	        'checkout-success@example.com'
	      ))`)
	exec(`DELETE FROM admin_audit_logs
	      WHERE admin_user_id IN (SELECT id FROM users
	        WHERE email LIKE 'test-encrypt-%@example.com'
	           OR email LIKE 'cart_test_%@example.com'
	           OR email LIKE 'checkout_auth_%@example.com')`)

	// 7. Test users — static known emails.
	exec(`DELETE FROM users WHERE email IN (
	      'reviewtest@example.com','reviewer2@example.com',
	      'admin_mfa@example.com','admin_no_mfa@example.com',
	      'user@example.com','cancel-pending@example.com',
	      'cancel-paid@example.com','cancel-shipped@example.com',
	      'retry@example.com','calc-test@example.com',
	      'checkout-success@example.com'
	)`)

	// 8. Dynamically-named test users (encryption_test, cart_test, checkout_flow).
	exec(`DELETE FROM users WHERE email LIKE 'test-encrypt-%@example.com'`)
	exec(`DELETE FROM users WHERE email LIKE 'cart_test_%@example.com'`)
	exec(`DELETE FROM users WHERE email LIKE 'checkout_auth_%@example.com'`)

	// 9a. cart_items referencing test products (cart_items.product_id has no CASCADE).
	exec(`DELETE FROM cart_items
	      WHERE product_id IN (
	        SELECT id FROM products
	        WHERE name LIKE 'Test %'
	           OR name LIKE 'Order Calc %'
	           OR name LIKE '%BrandTest%'
	      )`)

	// 9b. order_items referencing test products (order_items.product_id has no CASCADE).
	exec(`DELETE FROM order_items
	      WHERE product_id IN (
	        SELECT id FROM products
	        WHERE name LIKE 'Test %'
	           OR name LIKE 'Order Calc %'
	           OR name LIKE '%BrandTest%'
	      )`)

	// 9b. Clean up orphaned orders that now have no items (if any were solely test-product orders).
	exec(`DELETE FROM orders
	      WHERE id NOT IN (SELECT DISTINCT order_id FROM order_items)
	        AND (guest_email IS NULL OR guest_email LIKE '%@example.com')
	        AND created_at > NOW() - INTERVAL '24 hours'`)

	// 9. Test products (name patterns used in cart_service_test, order_calc_test, faceted_search_test).
	exec(`DELETE FROM products
	      WHERE name LIKE 'Test %'
	         OR name LIKE 'Order Calc %'
	         OR name LIKE '%BrandTest%'`)

	// 10. Test shipping method (static row inserted when no active method is found).
	exec(`DELETE FROM shipping_methods WHERE name = 'Test Shipping'`)
	exec(`DELETE FROM shipping_methods WHERE id = '00000000-0000-0000-0000-000000000001'`)
}

