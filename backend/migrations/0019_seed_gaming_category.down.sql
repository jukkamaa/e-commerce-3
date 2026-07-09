-- 0019_seed_gaming_category.down.sql

DELETE FROM products WHERE name IN ('Pro Ergonomic Gaming Chair', 'RGB LED Gaming Desk', 'Adjustable Footrest');
DELETE FROM categories WHERE name = 'Gaming Gear & Furniture';
