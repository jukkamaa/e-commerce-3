-- 0019_seed_gaming_category.up.sql

DO $$
DECLARE
    cat_id uuid;
BEGIN
    -- Try to find or create the category 'Gaming Gear & Furniture'
    SELECT id INTO cat_id FROM categories WHERE name = 'Gaming Gear & Furniture' LIMIT 1;
    IF cat_id IS NULL THEN
        cat_id := uuid_generate_v4();
        INSERT INTO categories (id, name, parent_id) VALUES (cat_id, 'Gaming Gear & Furniture', NULL);
    END IF;

    -- Insert products and their corresponding dimensions and mock images
    WITH new_products AS (
        INSERT INTO products (
            name, description, price, stock_qty, category_id, brand, attributes,
            weight_metric, width_metric, height_metric, depth_metric,
            weight_imperial, width_imperial, height_imperial, depth_imperial
        ) VALUES
        (
            'Pro Ergonomic Gaming Chair',
            'Sleek, high-back gaming chair with adjustable armrests and premium PU leather finish.',
            299.99, 50, cat_id, 'ErgoSeat',
            '{"color": "red/black", "material": "PU Leather", "ergonomic": true, "adjustable_armrests": true}'::jsonb,
            22.5000, 68.0000, 135.0000, 65.0000,
            49.6000, 26.8000, 53.1000, 25.6000
        ),
        (
            'RGB LED Gaming Desk',
            'Spacious carbon fiber gaming desk featuring dynamic, customizable RGB LED strip lighting.',
            189.99, 35, cat_id, 'LumiDesk',
            '{"color": "carbon fiber black", "led_lighting": true, "headphone_hook": true, "cup_holder": true}'::jsonb,
            24.0000, 120.0000, 75.0000, 60.0000,
            52.9000, 47.2000, 29.5000, 23.6000
        ),
        (
            'Adjustable Footrest',
            'Ergonomic under-desk footrest with memory foam cushioning for maximum comfort.',
            49.99, 100, cat_id, 'ErgoSeat',
            '{"color": "black", "material": "Memory Foam"}'::jsonb,
            1.5000, 40.0000, 15.0000, 30.0000,
            3.3000, 15.7000, 5.9000, 11.8000
        )
        RETURNING id, name
    )
    INSERT INTO product_images (product_id, url)
    SELECT id, '/mockups/' || replace(lower(name), ' ', '-') || '.webp' FROM new_products;
END $$;
