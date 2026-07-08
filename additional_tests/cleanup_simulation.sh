#!/bin/bash

# Exit immediately if a command exits with a non-zero status
set -e

# Determine directory structure and move to root dir
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$ROOT_DIR"

echo "=== E-Commerce Simulation Cleanup Script ==="

# Define the container name and connection details
DB_CONTAINER="ecommerce-postgres"
DB_USER="app"
DB_NAME="app"

# Verify that the database container is running
if ! docker ps --format '{{.Names}}' | grep -q "^${DB_CONTAINER}$"; then
    echo "Error: Database container '$DB_CONTAINER' is not running."
    echo "Please start the stack with 'docker compose up -d' first."
    exit 1
fi

echo "Executing cleanup transaction on database..."

docker exec -i "$DB_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" <<EOF
BEGIN;

-- 1. Restore product stock quantities from simulated orders
UPDATE products p
SET stock_qty = p.stock_qty + ordered.total_qty, updated_at = now()
FROM (
    SELECT oi.product_id, SUM(oi.qty) as total_qty
    FROM order_items oi
    JOIN orders o ON o.id = oi.order_id
    WHERE o.guest_email LIKE 'sim_user_%'
       OR o.user_id IN (SELECT id FROM users WHERE email LIKE 'sim_user_%')
    GROUP BY oi.product_id
) ordered
WHERE p.id = ordered.product_id;

-- 2. Delete review votes for reviews belonging to simulated users
DELETE FROM review_votes 
WHERE user_id IN (SELECT id FROM users WHERE email LIKE 'sim_user_%')
   OR review_id IN (SELECT id FROM reviews WHERE user_id IN (SELECT id FROM users WHERE email LIKE 'sim_user_%'));

-- 3. Delete reviews written by simulated users
DELETE FROM reviews 
WHERE user_id IN (SELECT id FROM users WHERE email LIKE 'sim_user_%');

-- 4. Delete orders (this automatically cascades to delete order_items, order_addresses, and payments)
DELETE FROM orders 
WHERE user_id IN (SELECT id FROM users WHERE email LIKE 'sim_user_%') 
   OR guest_email LIKE 'sim_user_%';

-- 5. Delete users (this cascades to delete oauth_accounts, refresh_tokens, password_resets, email_verifications, addresses, carts, and cart_items)
DELETE FROM users 
WHERE email LIKE 'sim_user_%';

COMMIT;
EOF

echo ""
echo "Cleanup completed successfully!"
echo "All simulated accounts, carts, orders, payments, addresses, and reviews have been purged."
echo "Product stock quantities have been fully restored to their pre-test values."
