package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"ecommerce/internal/domain"
	"ecommerce/internal/repo"
)

// IndexerWorker consumes product.changed events from the queue and indexes or deletes documents in Elasticsearch.
type IndexerWorker struct {
	productRepo *repo.ProductRepo
}

// NewIndexerWorker creates a new IndexerWorker instance.
func NewIndexerWorker(productRepo *repo.ProductRepo) *IndexerWorker {
	return &IndexerWorker{
		productRepo: productRepo,
	}
}

// ProductChangedEvent matches the payload published by AdminService.
type ProductChangedEvent struct {
	Action  string         `json:"action"` // "create", "update", "delete"
	Product domain.Product `json:"product"`
}

// ProcessProductChanged handles indexing updates based on event actions.
func (w *IndexerWorker) ProcessProductChanged(ctx context.Context, body []byte) error {
	var event ProductChangedEvent
	if err := json.Unmarshal(body, &event); err != nil {
		return fmt.Errorf("failed to unmarshal ProductChangedEvent: %w", err)
	}

	log.Printf("IndexerWorker: Processing product changed event (Action: %s, Product ID: %s)", event.Action, event.Product.ID)

	switch event.Action {
	case "create", "update":
		if err := w.productRepo.IndexProduct(ctx, event.Product); err != nil {
			return fmt.Errorf("failed to upsert product in index: %w", err)
		}
		log.Printf("IndexerWorker: Successfully indexed product (Product ID: %s)", event.Product.ID)
	case "delete":
		if err := w.productRepo.DeleteProductFromIndex(ctx, event.Product.ID); err != nil {
			return fmt.Errorf("failed to delete product from index: %w", err)
		}
		log.Printf("IndexerWorker: Successfully deleted product from index (Product ID: %s)", event.Product.ID)
	default:
		log.Printf("IndexerWorker: Unknown event action '%s', ignoring", event.Action)
	}

	return nil
}
