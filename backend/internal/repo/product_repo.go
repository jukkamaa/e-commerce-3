// Package repo implements the data access layer, executing raw SQL queries
// against PostgreSQL using the pgx connection pool.
package repo

import (
	"context" // For query context.
	"errors"  // For sentinel errors.
	"fmt"
	"log"
	"net/http"
	"time"

	"ecommerce/internal/domain" // Domain model types

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool" // DB pool
)

// ProductRepo manages database operations for products, including dynamic list querying,
// product detail lookups, distinct brand retrieval, and search auto-complete suggestions.
// Principle: Repository abstractions encapsulate database queries, isolating services from SQL dialects.
type ProductRepo struct {
	pool       *pgxpool.Pool // Shared PostgreSQL connection pool.
	esURL      string
	httpClient *http.Client
}

// NewProductRepo constructs and returns a new ProductRepo instance with the database pool injected.
func NewProductRepo(pool *pgxpool.Pool) *ProductRepo {
	return &ProductRepo{pool: pool} // Store pool inside repo.
}

// SetElasticsearchURL initializes the Elasticsearch URL and HTTP client.
func (r *ProductRepo) SetElasticsearchURL(url string) {
	r.esURL = url
	r.httpClient = &http.Client{
		Timeout: 5 * time.Second,
	}
}

// List queries products matching the dynamic parameters within domain.ProductFilter (faceted search).
// It constructs SQL dynamically while using placeholder parameters ($1, $2) to protect against SQL Injection.
// - Aggregates related product images into a single JSON array per product (`json_agg` + `json_build_object`).
// - Dynamically computes the average rating from the reviews table.
// - Supports filtering by Category, Price Range, Title/Description keyword, Brand, and Min Average Rating.
// - Implements sorting choices: price (asc/desc), average customer rating, or full-text relevance (`ts_rank`).
func (r *ProductRepo) List(ctx context.Context, filter domain.ProductFilter) ([]domain.Product, error) {
	var esIDs []string
	var esErr error
	if r.esURL != "" && filter.Query != "" {
		esIDs, esErr = r.SearchProductIDs(ctx, filter.Query)
		if esErr != nil {
			log.Printf("Elasticsearch search failed: %v. Falling back to Postgres ILIKE.", esErr)
		} else if len(esIDs) == 0 {
			// If Elasticsearch is enabled and found nothing, catalog search results should be empty
			return []domain.Product{}, nil
		}
	}

	// Base query: price::text ensures numeric precision is kept as string in Go.
	// COALESCE with json_agg retrieves related product_images as a single JSON array per product.
	query := `
		SELECT 
			p.id, p.name, p.description, p.price::text, p.stock_qty, p.category_id, p.brand, p.attributes, 
			/* Querying metric weight and dimensions (width, height, depth) */
			p.weight_metric, p.width_metric, p.height_metric, p.depth_metric,
			/* Querying imperial weight and dimensions (width, height, depth) */
			p.weight_imperial, p.width_imperial, p.height_imperial, p.depth_imperial,
			/* Compute average customer rating from active reviews */
			COALESCE((SELECT AVG(rating) FROM reviews WHERE product_id = p.id AND is_hidden = false), 0.0) AS avg_rating,
			COALESCE(
				(
					SELECT json_agg(json_build_object('id', pi.id, 'url', pi.url, 'is_main', (pi.sort_order = 0))) 
					FROM product_images pi 
					WHERE pi.product_id = p.id
				), 
				'[]'::json
			) AS images,
			p.created_at, p.updated_at
		FROM products p
		WHERE 1=1`

	var args []interface{}
	argID := 1

	// Dynamic Filtering logic:
	// Only append conditions if the user provided a value.

	// Filter by category
	if filter.CategoryID != "" {
		query += fmt.Sprintf(" AND p.category_id = $%d", argID)
		args = append(args, filter.CategoryID)
		argID++
	}

	// Filter by minimum price
	if filter.MinPrice > 0 {
		query += fmt.Sprintf(" AND p.price >= $%d", argID)
		args = append(args, filter.MinPrice)
		argID++
	}

	// Filter by Maximum price
	if filter.MaxPrice > 0 {
		query += fmt.Sprintf(" AND p.price <= $%d", argID)
		args = append(args, filter.MaxPrice)
		argID++
	}

	// Partial match search (name or description)
	if filter.Query != "" {
		if r.esURL != "" && esErr == nil {
			query += fmt.Sprintf(" AND p.id = ANY($%d)", argID)
			args = append(args, esIDs)
			argID++
		} else {
			// Use ILIKE for case-insensive search.
			query += fmt.Sprintf(" AND (p.name ILIKE $%d OR p.description ILIKE $%d)", argID, argID)
			args = append(args, "%"+filter.Query+"%")
			argID++
		}
	}

	// Filter by brand
	if filter.Brand != "" {
		query += fmt.Sprintf(" AND p.brand = $%d", argID)
		args = append(args, filter.Brand)
		argID++
	}

	// Filter by minimum customer rating
	if filter.MinRating > 0 {
		query += fmt.Sprintf(" AND COALESCE((SELECT AVG(rating) FROM reviews WHERE product_id = p.id AND is_hidden = false), 0.0) >= $%d", argID)
		args = append(args, filter.MinRating)
		argID++
	}

	// Sort order based on user criteria
	switch filter.Sort {
	case "price_asc":
		query += " ORDER BY p.price ASC"
	case "price_desc":
		query += " ORDER BY p.price DESC"
	case "rating":
		/* Sort by dynamic average customer rating descending */
		query += " ORDER BY avg_rating DESC, p.created_at DESC"
	case "relevance":
		/* Sort by Full-Text Search rank if search query is provided, fallback to newest */
		if filter.Query != "" {
			if r.esURL != "" && esErr == nil {
				query += fmt.Sprintf(" ORDER BY array_position($%d::uuid[], p.id), p.created_at DESC", argID)
				args = append(args, esIDs)
				argID++
			} else {
				query += fmt.Sprintf(" ORDER BY ts_rank(to_tsvector('simple', p.name || ' ' || p.description), plainto_tsquery('simple', $%d)) DESC, p.created_at DESC", argID)
				args = append(args, filter.Query)
				argID++
			}
		} else {
			query += " ORDER BY p.created_at DESC"
		}
	default:
		// Default to newest
		query += " ORDER BY p.created_at DESC"
	}

	// Execute the dynamic query
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("repo query failed: %w", err)
	}
	defer rows.Close()
	out := []domain.Product{}
	for rows.Next() {
		var p domain.Product

		// pgx handles scanning directly into map[string]any for JSONB columns!
		if err := rows.Scan(
			&p.ID, &p.Name, &p.Description, &p.Price, &p.StockQty, &p.CategoryID, &p.Brand, &p.Attributes, 
			/* Scan the newly added metric and imperial columns into our Go domain.Product fields */
			&p.WeightMetric, &p.WidthMetric, &p.HeightMetric, &p.DepthMetric,
			&p.WeightImperial, &p.WidthImperial, &p.HeightImperial, &p.DepthImperial,
			&p.AvgRating, // Scan dynamic average customer rating
			&p.Images, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("repo scan failed: %w", err)
		}
		out = append(out, p)
	}

	return out, rows.Err()

}

// GetByID retrieves a single product record from PostgreSQL by its UUID.
// It maps database ErrNoRows to domain.ErrNotFound to keep business layers decoupled from pgx.
func (r *ProductRepo) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	row := r.pool.QueryRow(ctx, `
        SELECT 
			p.id, p.name, p.description, p.price::text, p.stock_qty, p.category_id, p.brand, p.attributes,
			/* Querying metric weight and dimensions (width, height, depth) */
			p.weight_metric, p.width_metric, p.height_metric, p.depth_metric,
			/* Querying imperial weight and dimensions (width, height, depth) */
			p.weight_imperial, p.width_imperial, p.height_imperial, p.depth_imperial,
			/* Compute average customer rating from active reviews */
			COALESCE((SELECT AVG(rating) FROM reviews WHERE product_id = p.id AND is_hidden = false), 0.0) AS avg_rating,
			COALESCE(
				(
					SELECT json_agg(json_build_object('id', pi.id, 'url', pi.url, 'is_main', (pi.sort_order = 0))) 
					FROM product_images pi 
					WHERE pi.product_id = p.id
				), 
				'[]'::json
			) AS images,
			p.created_at, p.updated_at
        FROM products p
        WHERE p.id = $1
    `, id)

	var p domain.Product
	err := row.Scan(
		&p.ID, &p.Name, &p.Description, &p.Price, &p.StockQty,
		&p.CategoryID, &p.Brand, &p.Attributes, 
		/* Scan the newly added metric and imperial columns into our Go domain.Product fields */
		&p.WeightMetric, &p.WidthMetric, &p.HeightMetric, &p.DepthMetric,
		&p.WeightImperial, &p.WidthImperial, &p.HeightImperial, &p.DepthImperial,
		&p.AvgRating, // Scan dynamic average customer rating
		&p.Images, &p.CreatedAt, &p.UpdatedAt,
	)

	if err != nil {
		// Here we map the database error to our custom sentinel error
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound // Using the reusable error value
		}
		return nil, fmt.Errorf("repo scan failed: %w", err)
	}

	return &p, nil
}

// ListBrands queries and returns a distinct list of non-empty manufacturer/brand names from the database in alphabetical order.
func (r *ProductRepo) ListBrands(ctx context.Context) ([]string, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT brand 
		FROM products 
		WHERE brand IS NOT NULL AND brand != '' 
		ORDER BY brand ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("repo query failed: %w", err)
	}
	defer rows.Close()

	var brands []string
	for rows.Next() {
		var brand string
		if err := rows.Scan(&brand); err != nil {
			return nil, fmt.Errorf("repo scan failed: %w", err)
		}
		brands = append(brands, brand)
	}
	return brands, rows.Err()
}

// GetSuggestions retrieves up to 5 matching distinct product/brand names that match the input query prefix.
// Used to support instant typing autocomplete search dropdowns on the frontend interface.
func (r *ProductRepo) GetSuggestions(ctx context.Context, prefix string) ([]string, error) {
	if r.esURL != "" {
		suggestions, err := r.SearchSuggestions(ctx, prefix)
		if err == nil {
			return suggestions, nil
		}
		log.Printf("Elasticsearch suggestions query failed: %v. Falling back to Postgres.", err)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT name 
		FROM products 
		WHERE name ILIKE $1 OR brand ILIKE $1
		ORDER BY name ASC 
		LIMIT 5
	`, "%"+prefix+"%")
	if err != nil {
		return nil, fmt.Errorf("repo query failed: %w", err)
	}
	defer rows.Close()

	var suggestions []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("repo scan failed: %w", err)
		}
		suggestions = append(suggestions, name)
	}
	return suggestions, rows.Err()
}

// DecrementStock decrements the product stock atomically and returns an error if stock is insufficient or product does not exist.
func (r *ProductRepo) DecrementStock(ctx context.Context, id string, qty int) error {
	res, err := r.pool.Exec(ctx, `
		UPDATE products
		SET stock_qty = stock_qty - $1, updated_at = now()
		WHERE id = $2 AND stock_qty >= $1
	`, qty, id)
	if err != nil {
		return fmt.Errorf("failed to decrement product stock: %w", err)
	}
	if res.RowsAffected() == 0 {
		return fmt.Errorf("insufficient stock or product not found")
	}
	return nil
}

// Create inserts a new product and its images inside a database transaction.
func (r *ProductRepo) Create(ctx context.Context, p *domain.Product) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	attrs := p.Attributes
	if attrs == nil {
		attrs = map[string]any{}
	}

	err = tx.QueryRow(ctx, `
		INSERT INTO products (
			name, description, price, stock_qty, category_id, brand, attributes,
			weight_metric, width_metric, height_metric, depth_metric,
			weight_imperial, width_imperial, height_imperial, depth_imperial,
			created_at, updated_at
		)
		VALUES ($1, $2, $3::numeric, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, now(), now())
		RETURNING id, created_at, updated_at
	`, p.Name, p.Description, p.Price, p.StockQty, p.CategoryID, p.Brand, attrs,
		p.WeightMetric, p.WidthMetric, p.HeightMetric, p.DepthMetric,
		p.WeightImperial, p.WidthImperial, p.HeightImperial, p.DepthImperial,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to insert product: %w", err)
	}

	for i, img := range p.Images {
		var imgID string
		err = tx.QueryRow(ctx, `
			INSERT INTO product_images (product_id, url, sort_order)
			VALUES ($1, $2, $3)
			RETURNING id
		`, p.ID, img.URL, i).Scan(&imgID)
		if err != nil {
			return fmt.Errorf("failed to insert product image: %w", err)
		}
		p.Images[i].ID = imgID
	}

	return tx.Commit(ctx)
}

// Update updates an existing product and its images inside a transaction.
func (r *ProductRepo) Update(ctx context.Context, p *domain.Product) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	attrs := p.Attributes
	if attrs == nil {
		attrs = map[string]any{}
	}

	res, err := tx.Exec(ctx, `
		UPDATE products
		SET name = $1, description = $2, price = $3::numeric, stock_qty = $4,
			category_id = $5, brand = $6, attributes = $7,
			weight_metric = $8, width_metric = $9, height_metric = $10, depth_metric = $11,
			weight_imperial = $12, width_imperial = $13, height_imperial = $14, depth_imperial = $15,
			updated_at = now()
		WHERE id = $16
	`, p.Name, p.Description, p.Price, p.StockQty, p.CategoryID, p.Brand, attrs,
		p.WeightMetric, p.WidthMetric, p.HeightMetric, p.DepthMetric,
		p.WeightImperial, p.WidthImperial, p.HeightImperial, p.DepthImperial,
		p.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update product: %w", err)
	}
	if res.RowsAffected() == 0 {
		return domain.ErrNotFound
	}

	_, err = tx.Exec(ctx, "DELETE FROM product_images WHERE product_id = $1", p.ID)
	if err != nil {
		return fmt.Errorf("failed to clear old product images: %w", err)
	}

	for i, img := range p.Images {
		var imgID string
		err = tx.QueryRow(ctx, `
			INSERT INTO product_images (product_id, url, sort_order)
			VALUES ($1, $2, $3)
			RETURNING id
		`, p.ID, img.URL, i).Scan(&imgID)
		if err != nil {
			return fmt.Errorf("failed to insert product image: %w", err)
		}
		p.Images[i].ID = imgID
	}

	return tx.Commit(ctx)
}

// Delete removes a product record.
func (r *ProductRepo) Delete(ctx context.Context, id string) error {
	res, err := r.pool.Exec(ctx, "DELETE FROM products WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}
	if res.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// GetCategoryName retrieves the category name associated with a given category ID.
func (r *ProductRepo) GetCategoryName(ctx context.Context, categoryID string) (string, error) {
	var name string
	err := r.pool.QueryRow(ctx, "SELECT name FROM categories WHERE id = $1", categoryID).Scan(&name)
	if err != nil {
		return "", err
	}
	return name, nil
}


