package repo

import (
	"context"
	"fmt"

	"ecommerce/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ShippingRepo manages database queries for shipping rates.
type ShippingRepo struct {
	pool *pgxpool.Pool
}

// NewShippingRepo constructs a new ShippingRepo.
func NewShippingRepo(pool *pgxpool.Pool) *ShippingRepo {
	return &ShippingRepo{pool: pool}
}

// ListActive retrieves all active shipping methods ordered by price ascending.
func (r *ShippingRepo) ListActive(ctx context.Context) ([]*domain.ShippingMethod, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, price::text, estimated_days, active
		FROM shipping_methods
		WHERE active = true
		ORDER BY price ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query shipping methods: %w", err)
	}
	defer rows.Close()

	var methods []*domain.ShippingMethod
	for rows.Next() {
		var sm domain.ShippingMethod
		err := rows.Scan(&sm.ID, &sm.Name, &sm.Price, &sm.EstimatedDays, &sm.Active)
		if err != nil {
			return nil, fmt.Errorf("failed to scan shipping method: %w", err)
		}
		methods = append(methods, &sm)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error on shipping methods query: %w", err)
	}

	return methods, nil
}

// GetByID retrieves a single shipping method by its UUID.
func (r *ShippingRepo) GetByID(ctx context.Context, id string) (*domain.ShippingMethod, error) {
	var sm domain.ShippingMethod
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, price::text, estimated_days, active
		FROM shipping_methods
		WHERE id = $1
	`, id).Scan(&sm.ID, &sm.Name, &sm.Price, &sm.EstimatedDays, &sm.Active)
	if err != nil {
		return nil, fmt.Errorf("failed to query shipping method by id: %w", err)
	}
	return &sm, nil
}

// ListAll retrieves all shipping methods ordered by price ascending.
func (r *ShippingRepo) ListAll(ctx context.Context) ([]*domain.ShippingMethod, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, price::text, estimated_days, active
		FROM shipping_methods
		ORDER BY price ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query all shipping methods: %w", err)
	}
	defer rows.Close()

	var methods []*domain.ShippingMethod
	for rows.Next() {
		var sm domain.ShippingMethod
		err := rows.Scan(&sm.ID, &sm.Name, &sm.Price, &sm.EstimatedDays, &sm.Active)
		if err != nil {
			return nil, fmt.Errorf("failed to scan shipping method: %w", err)
		}
		methods = append(methods, &sm)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error on shipping methods query: %w", err)
	}

	return methods, nil
}

// Create inserts a new shipping method into the database.
func (r *ShippingRepo) Create(ctx context.Context, sm *domain.ShippingMethod) error {
	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO shipping_methods (name, price, estimated_days, active)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, sm.Name, sm.Price, sm.EstimatedDays, sm.Active).Scan(&id)
	if err != nil {
		return fmt.Errorf("failed to insert shipping method: %w", err)
	}
	sm.ID = id
	return nil
}

// Update updates an existing shipping method in the database.
func (r *ShippingRepo) Update(ctx context.Context, sm *domain.ShippingMethod) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE shipping_methods
		SET name = $1, price = $2, estimated_days = $3, active = $4
		WHERE id = $5
	`, sm.Name, sm.Price, sm.EstimatedDays, sm.Active, sm.ID)
	if err != nil {
		return fmt.Errorf("failed to update shipping method: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// Delete removes a shipping method from the database by its ID.
func (r *ShippingRepo) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM shipping_methods
		WHERE id = $1
	`, id)
	if err != nil {
		return fmt.Errorf("failed to delete shipping method: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}


