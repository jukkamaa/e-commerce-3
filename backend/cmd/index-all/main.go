package main

import (
	"bufio"
	"context"
	"log"
	"os"
	"strings"

	"ecommerce/internal/config"
	"ecommerce/internal/db"
	"ecommerce/internal/domain"
	"ecommerce/internal/repo"
)

func loadEnvFile(path string) {
	file, err := os.Open(path)
	if err != nil {
		log.Printf("Warning: Could not open .env file: %v", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Strip inline comments
		if idx := strings.Index(line, "#"); idx != -1 {
			line = strings.TrimSpace(line[:idx])
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			val := strings.TrimSpace(parts[1])
			// Strip quotes if present
			val = strings.Trim(val, `"'`)
			os.Setenv(key, val)
		}
	}
}

func main() {
	// Load environment variables from the parent .env file
	loadEnvFile("../.env")

	// Override container network hostnames to map to localhost ports
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("ELASTICSEARCH_URL", "http://localhost:9200")

	cfg := config.Load()
	ctx := context.Background()

	pool, err := db.NewPostgresPool(ctx, cfg)
	if err != nil {
		log.Fatalf("failed to connect to DB: %v", err)
	}
	defer pool.Close()

	productRepo := repo.NewProductRepo(pool)
	productRepo.SetElasticsearchURL(cfg.ElasticsearchURL)

	// Fetch all products
	products, err := productRepo.List(ctx, domain.ProductFilter{})
	if err != nil {
		log.Fatalf("failed to list products: %v", err)
	}

	log.Printf("Indexing %d products into Elasticsearch...", len(products))
	for _, p := range products {
		err := productRepo.IndexProduct(ctx, p)
		if err != nil {
			log.Printf("Failed to index product %s (%s): %v", p.Name, p.ID, err)
		} else {
			log.Printf("Indexed product: %s (%s)", p.Name, p.ID)
		}
	}
	log.Println("Indexing complete!")
}
