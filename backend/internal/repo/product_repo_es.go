package repo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"ecommerce/internal/domain"
)

// InitIndex checks if the "/products" index exists. If not, it creates it with mappings.
func (r *ProductRepo) InitIndex(ctx context.Context) error {
	if r.esURL == "" {
		return nil
	}

	// 1. Check if products index exists
	req, err := http.NewRequestWithContext(ctx, "HEAD", r.esURL+"/products", nil)
	if err != nil {
		return fmt.Errorf("failed to create HEAD request: %w", err)
	}

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute HEAD request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		// Index already exists
		return nil
	}

	// 2. Index doesn't exist, create it with mapped fields
	mapping := `{
		"mappings": {
			"properties": {
				"id": { "type": "keyword" },
				"name": { "type": "text" },
				"description": { "type": "text" },
				"price": { "type": "double" },
				"brand": { "type": "text" },
				"category_id": { "type": "keyword" }
			}
		}
	}`

	req, err = http.NewRequestWithContext(ctx, "PUT", r.esURL+"/products", bytes.NewBufferString(mapping))
	if err != nil {
		return fmt.Errorf("failed to create PUT request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err = r.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute PUT request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("failed to create products index, status: %d", resp.StatusCode)
	}

	return nil
}

// IndexProduct performs an upsert of the product document inside Elasticsearch index.
func (r *ProductRepo) IndexProduct(ctx context.Context, p domain.Product) error {
	if r.esURL == "" {
		return nil
	}

	// Build document
	doc := map[string]any{
		"id":          p.ID,
		"name":        p.Name,
		"description": p.Description,
	}

	if priceVal, err := strconv.ParseFloat(p.Price, 64); err == nil {
		doc["price"] = priceVal
	} else {
		doc["price"] = 0.0
	}

	if p.Brand != nil {
		doc["brand"] = *p.Brand
	} else {
		doc["brand"] = ""
	}

	if p.CategoryID != nil {
		doc["category_id"] = *p.CategoryID
	} else {
		doc["category_id"] = ""
	}

	bodyBytes, err := json.Marshal(doc)
	if err != nil {
		return fmt.Errorf("failed to marshal document for indexing: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "PUT", fmt.Sprintf("%s/products/_doc/%s", r.esURL, p.ID), bytes.NewBuffer(bodyBytes))
	if err != nil {
		return fmt.Errorf("failed to create PUT index request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute PUT index request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("failed to index product, status: %d", resp.StatusCode)
	}

	return nil
}

// DeleteProductFromIndex deletes the product document from Elasticsearch by ID.
func (r *ProductRepo) DeleteProductFromIndex(ctx context.Context, id string) error {
	if r.esURL == "" {
		return nil
	}

	req, err := http.NewRequestWithContext(ctx, "DELETE", fmt.Sprintf("%s/products/_doc/%s", r.esURL, id), nil)
	if err != nil {
		return fmt.Errorf("failed to create DELETE index request: %w", err)
	}

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute DELETE index request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotFound {
		return fmt.Errorf("failed to delete product from index, status: %d", resp.StatusCode)
	}

	return nil
}

type ESSearchResponse struct {
	Hits struct {
		Hits []struct {
			ID     string `json:"_id"`
			Source struct {
				ID string `json:"id"`
			} `json:"_source"`
		} `json:"hits"`
	} `json:"hits"`
}

// SearchProductIDs executes a multi-match fuzzy query on Elasticsearch and returns matching product IDs.
func (r *ProductRepo) SearchProductIDs(ctx context.Context, q string) ([]string, error) {
	if r.esURL == "" {
		return nil, nil
	}

	queryObj := map[string]any{
		"query": map[string]any{
			"multi_match": map[string]any{
				"query":     q,
				"fields":    []string{"name^3", "description"},
				"fuzziness": "AUTO",
			},
		},
		"_source": []string{"id"},
		"size":    100, // retrieve enough matches
	}

	bodyBytes, err := json.Marshal(queryObj)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal search query: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", r.esURL+"/products/_search", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create POST search request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute search request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("search request failed with status: %d", resp.StatusCode)
	}

	var searchResp ESSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&searchResp); err != nil {
		return nil, fmt.Errorf("failed to decode search response: %w", err)
	}

	ids := make([]string, 0, len(searchResp.Hits.Hits))
	for _, hit := range searchResp.Hits.Hits {
		if hit.Source.ID != "" {
			ids = append(ids, hit.Source.ID)
		} else {
			ids = append(ids, hit.ID)
		}
	}

	return ids, nil
}

type ESSuggestResponse struct {
	Hits struct {
		Hits []struct {
			Source struct {
				Name string `json:"name"`
			} `json:"_source"`
		} `json:"hits"`
	} `json:"hits"`
}

// SearchSuggestions uses a match_phrase_prefix query to return autocomplete product names.
func (r *ProductRepo) SearchSuggestions(ctx context.Context, prefix string) ([]string, error) {
	if r.esURL == "" {
		return nil, nil
	}

	queryObj := map[string]any{
		"query": map[string]any{
			"multi_match": map[string]any{
				"query":  prefix,
				"type":   "phrase_prefix",
				"fields": []string{"name", "brand"},
			},
		},
		"_source": []string{"name"},
		"size":    20,
	}

	bodyBytes, err := json.Marshal(queryObj)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal suggestions query: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", r.esURL+"/products/_search", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create POST suggestions request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute suggestions request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("suggestions request failed with status: %d", resp.StatusCode)
	}

	var suggestResp ESSuggestResponse
	if err := json.NewDecoder(resp.Body).Decode(&suggestResp); err != nil {
		return nil, fmt.Errorf("failed to decode suggestions response: %w", err)
	}

	uniqueSuggestions := make([]string, 0, 5)
	seen := make(map[string]bool)
	for _, hit := range suggestResp.Hits.Hits {
		name := hit.Source.Name
		if name != "" && !seen[name] {
			seen[name] = true
			uniqueSuggestions = append(uniqueSuggestions, name)
			if len(uniqueSuggestions) == 5 {
				break
			}
		}
	}

	return uniqueSuggestions, nil
}
