// Package repo implements the data access layer, executing raw SQL queries
// against PostgreSQL using the pgx connection pool.
package repo

import (
	"context"
	"errors"
	"fmt"

	"ecommerce/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// CategoryRepo manages database operations for product categories inside the `categories` table.
type CategoryRepo struct {
	pool *pgxpool.Pool // Shared PostgreSQL connection pool.
}

// NewCategoryRepo acts as a constructor function to instantiate a CategoryRepo with its pool dependency.
func NewCategoryRepo(pool *pgxpool.Pool) *CategoryRepo {
	return &CategoryRepo{pool: pool}
}

// List retrieves all categories from PostgreSQL ordered alphabetically by their name.
// It maps database rows to a slice of domain.Category structures.
func (r *CategoryRepo) List(ctx context.Context) ([]domain.Category, error) {

	// Executing the query to retrieve all categories.
	rows, err := r.pool.Query(ctx, "SELECT id, name, parent_id FROM categories ORDER BY name ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Initializing an empty slice for categories.
	categories := []domain.Category{}

	// Iterating over query result set rows.
	for rows.Next() {
		var c domain.Category

		// Reading column values into the category structure fields.
		if err := rows.Scan(&c.ID, &c.Name, &c.ParentID); err != nil {
			return nil, err
		}

		// Appending record to list.
		categories = append(categories, c)
	}

	return categories, rows.Err()
}

// GetByID retrieves a single category by UUID.
func (r *CategoryRepo) GetByID(ctx context.Context, id string) (*domain.Category, error) {
	var c domain.Category
	err := r.pool.QueryRow(ctx, "SELECT id, name, parent_id FROM categories WHERE id = $1", id).
		Scan(&c.ID, &c.Name, &c.ParentID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("failed to get category: %w", err)
	}
	return &c, nil
}

// Create inserts a new category and sets the generated ID.
func (r *CategoryRepo) Create(ctx context.Context, c *domain.Category) error {
	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO categories (name, parent_id)
		VALUES ($1, $2)
		RETURNING id
	`, c.Name, c.ParentID).Scan(&id)
	if err != nil {
		return fmt.Errorf("failed to create category: %w", err)
	}
	c.ID = id
	return nil
}

// Update modifies an existing category's fields.
func (r *CategoryRepo) Update(ctx context.Context, c *domain.Category) error {
	res, err := r.pool.Exec(ctx, `
		UPDATE categories
		SET name = $1, parent_id = $2
		WHERE id = $3
	`, c.Name, c.ParentID, c.ID)
	if err != nil {
		return fmt.Errorf("failed to update category: %w", err)
	}
	if res.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// Delete deletes a category.
func (r *CategoryRepo) Delete(ctx context.Context, id string) error {
	res, err := r.pool.Exec(ctx, "DELETE FROM categories WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete category: %w", err)
	}
	if res.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

