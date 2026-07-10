package service

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"

	"ecommerce/internal/domain"
	"ecommerce/internal/observability"
	"ecommerce/internal/queue"
	"ecommerce/internal/repo"
)

// AdminService orchestrates administrative operations and handles context-aware audit logging.
type AdminService struct {
	adminRepo    *repo.AdminRepo
	productRepo  *repo.ProductRepo
	categoryRepo *repo.CategoryRepo
	userRepo     *repo.UserRepo
	orderRepo    *repo.OrderRepo
	reviewRepo   *repo.ReviewRepo
	shippingRepo *repo.ShippingRepo
	eventBus     queue.EventBus
}

// NewAdminService constructs a new AdminService.
func NewAdminService(
	adminRepo *repo.AdminRepo,
	productRepo *repo.ProductRepo,
	categoryRepo *repo.CategoryRepo,
	userRepo *repo.UserRepo,
	orderRepo *repo.OrderRepo,
	reviewRepo *repo.ReviewRepo,
	shippingRepo *repo.ShippingRepo,
	eventBus queue.EventBus,
) *AdminService {
	return &AdminService{
		adminRepo:    adminRepo,
		productRepo:  productRepo,
		categoryRepo: categoryRepo,
		userRepo:     userRepo,
		orderRepo:    orderRepo,
		reviewRepo:   reviewRepo,
		shippingRepo: shippingRepo,
		eventBus:     eventBus,
	}
}

// getContextMetadata extracts metadata keys from a standard context.
func getContextMetadata(ctx context.Context) (ip *string, ua *string, rid *string) {
	if v := ctx.Value("client_ip"); v != nil {
		if s, ok := v.(string); ok {
			ip = &s
		}
	}
	if v := ctx.Value("user_agent"); v != nil {
		if s, ok := v.(string); ok {
			ua = &s
		}
	}
	if v := ctx.Value("request_id"); v != nil {
		if s, ok := v.(string); ok {
			rid = &s
		}
	}
	return
}

// writeAuditLog helper builds and records an admin audit log entry.
func (s *AdminService) writeAuditLog(ctx context.Context, adminUserID, action, targetType string, targetID *string, before, after []byte) {
	ip, ua, rid := getContextMetadata(ctx)
	log := domain.AdminAuditLog{
		AdminUserID: adminUserID,
		Action:      action,
		TargetType:  targetType,
		TargetID:    targetID,
		Before:      before,
		After:       after,
		ClientIP:    ip,
		UserAgent:   ua,
		RequestID:   rid,
	}
	_ = s.adminRepo.WriteAuditLog(ctx, log)
}

// validateProduct performs semantic validation on a product's price, quantity, and category.
func (s *AdminService) validateProduct(ctx context.Context, p *domain.Product) error {
	price, err := strconv.ParseFloat(p.Price, 64)
	if err != nil || price <= 0 {
		return fmt.Errorf("%w: price must be positive and valid numeric format", ErrValidation)
	}
	if p.StockQty < 0 {
		return fmt.Errorf("%w: stock quantity cannot be negative", ErrValidation)
	}
	if p.CategoryID != nil && *p.CategoryID != "" {
		_, err := s.categoryRepo.GetByID(ctx, *p.CategoryID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return fmt.Errorf("%w: category not found", ErrValidation)
			}
			return err
		}
	}
	return nil
}

// CreateProduct inserts a new product and logs it.
func (s *AdminService) CreateProduct(ctx context.Context, adminUserID string, p *domain.Product) error {
	if err := s.validateProduct(ctx, p); err != nil {
		return err
	}
	err := s.productRepo.Create(ctx, p)
	if err != nil {
		return err
	}
	afterBytes, _ := json.Marshal(p)
	s.writeAuditLog(ctx, adminUserID, "product.create", "product", &p.ID, nil, afterBytes)

	if s.eventBus != nil {
		event := queue.ProductChangedEvent{
			Action:  "create",
			Product: *p,
		}
		if err := s.eventBus.Publish(ctx, "commerce.events", "product.changed", event); err != nil {
			log.Printf("AdminService: Failed to publish product.changed create event for %s: %v", p.ID, err)
		}
	}
	return nil
}

// UpdateProduct updates a product, recording before/after states.
func (s *AdminService) UpdateProduct(ctx context.Context, adminUserID string, p *domain.Product) error {
	if err := s.validateProduct(ctx, p); err != nil {
		return err
	}
	beforeProduct, err := s.productRepo.GetByID(ctx, p.ID)
	if err != nil {
		return err
	}
	beforeBytes, _ := json.Marshal(beforeProduct)

	err = s.productRepo.Update(ctx, p)
	if err != nil {
		return err
	}

	afterProduct, err := s.productRepo.GetByID(ctx, p.ID)
	if err != nil {
		return err
	}
	afterBytes, _ := json.Marshal(afterProduct)

	s.writeAuditLog(ctx, adminUserID, "product.update", "product", &p.ID, beforeBytes, afterBytes)

	if s.eventBus != nil {
		event := queue.ProductChangedEvent{
			Action:  "update",
			Product: *afterProduct,
		}
		if err := s.eventBus.Publish(ctx, "commerce.events", "product.changed", event); err != nil {
			log.Printf("AdminService: Failed to publish product.changed update event for %s: %v", p.ID, err)
		}
	}
	return nil
}

// DeleteProduct deletes a product.
func (s *AdminService) DeleteProduct(ctx context.Context, adminUserID string, id string) error {
	beforeProduct, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	beforeBytes, _ := json.Marshal(beforeProduct)

	err = s.productRepo.Delete(ctx, id)
	if err != nil {
		return err
	}

	s.writeAuditLog(ctx, adminUserID, "product.delete", "product", &id, beforeBytes, nil)

	if s.eventBus != nil {
		event := queue.ProductChangedEvent{
			Action:  "delete",
			Product: *beforeProduct,
		}
		if err := s.eventBus.Publish(ctx, "commerce.events", "product.changed", event); err != nil {
			log.Printf("AdminService: Failed to publish product.changed delete event for %s: %v", id, err)
		}
	}
	return nil
}

// CreateCategory inserts a new category and logs it.
func (s *AdminService) CreateCategory(ctx context.Context, adminUserID string, c *domain.Category) error {
	err := s.categoryRepo.Create(ctx, c)
	if err != nil {
		return err
	}
	afterBytes, _ := json.Marshal(c)
	s.writeAuditLog(ctx, adminUserID, "category.create", "category", &c.ID, nil, afterBytes)
	return nil
}

// UpdateCategory updates a category.
func (s *AdminService) UpdateCategory(ctx context.Context, adminUserID string, c *domain.Category) error {
	beforeCat, err := s.categoryRepo.GetByID(ctx, c.ID)
	if err != nil {
		return err
	}
	beforeBytes, _ := json.Marshal(beforeCat)

	err = s.categoryRepo.Update(ctx, c)
	if err != nil {
		return err
	}

	afterBytes, _ := json.Marshal(c)
	s.writeAuditLog(ctx, adminUserID, "category.update", "category", &c.ID, beforeBytes, afterBytes)
	return nil
}

// DeleteCategory deletes a category.
func (s *AdminService) DeleteCategory(ctx context.Context, adminUserID string, id string) error {
	beforeCat, err := s.categoryRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	beforeBytes, _ := json.Marshal(beforeCat)

	err = s.categoryRepo.Delete(ctx, id)
	if err != nil {
		return err
	}

	s.writeAuditLog(ctx, adminUserID, "category.delete", "category", &id, beforeBytes, nil)
	return nil
}

// UpdateOrderStatus transitions an order to a new status.
func (s *AdminService) UpdateOrderStatus(ctx context.Context, adminUserID string, orderID string, status string) error {
	order, items, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return err
	}
	beforeBytes, _ := json.Marshal(order)

	// Stock Rollback Logic matching business constraints
	rollbackStock := (order.Status == "PENDING_PAYMENT" || order.Status == "PAYMENT_FAILED" || order.Status == "PAID" || order.Status == "PROCESSING") && (status == "CANCELLED" || status == "REFUNDED")

	err = s.orderRepo.UpdateStatusWithStockRollback(ctx, orderID, status, rollbackStock, items)
	if err != nil {
		return err
	}

	// Track refund values
	if status == "REFUNDED" {
		if val, err := strconv.ParseFloat(order.GrandTotal, 64); err == nil {
			observability.RefundedTotalCents.Add(val * 100)
		}
	}

	updatedOrder, _, err := s.orderRepo.GetByID(ctx, orderID)
	if err != nil {
		return err
	}
	afterBytes, _ := json.Marshal(updatedOrder)

	s.writeAuditLog(ctx, adminUserID, "order.update_status", "order", &orderID, beforeBytes, afterBytes)
	return nil
}

// RefundOrder marks an order as REFUNDED and triggers catalog stock rollbacks.
func (s *AdminService) RefundOrder(ctx context.Context, adminUserID string, orderID string) error {
	return s.UpdateOrderStatus(ctx, adminUserID, orderID, "REFUNDED")
}

// AssignUserRole updates the role of a user.
func (s *AdminService) AssignUserRole(ctx context.Context, adminUserID string, targetUserID string, role string) error {
	targetUser, err := s.userRepo.GetByID(ctx, targetUserID)
	if err != nil {
		return err
	}
	beforeBytes, _ := json.Marshal(targetUser)

	err = s.userRepo.UpdateRole(ctx, targetUserID, role)
	if err != nil {
		return err
	}

	updatedUser, err := s.userRepo.GetByID(ctx, targetUserID)
	if err != nil {
		return err
	}
	afterBytes, _ := json.Marshal(updatedUser)

	s.writeAuditLog(ctx, adminUserID, "user.update_role", "user", &targetUserID, beforeBytes, afterBytes)
	return nil
}

// UpdateUser updates general configurations (email, role, locked status) of a user account.
func (s *AdminService) UpdateUser(ctx context.Context, adminUserID string, targetUserID string, email string, role string, isLocked bool) error {
	if adminUserID == targetUserID {
		return errors.New("cannot edit details of your own admin user account")
	}

	targetUser, err := s.userRepo.GetByID(ctx, targetUserID)
	if err != nil {
		return err
	}
	beforeBytes, _ := json.Marshal(targetUser)

	err = s.userRepo.UpdateUser(ctx, targetUserID, email, role, isLocked)
	if err != nil {
		return err
	}

	updatedUser, err := s.userRepo.GetByID(ctx, targetUserID)
	if err != nil {
		return err
	}
	afterBytes, _ := json.Marshal(updatedUser)

	s.writeAuditLog(ctx, adminUserID, "user.update", "user", &targetUserID, beforeBytes, afterBytes)
	return nil
}

// DeleteUser permanently removes a user account from the system.
func (s *AdminService) DeleteUser(ctx context.Context, adminUserID string, targetUserID string) error {
	if adminUserID == targetUserID {
		return errors.New("cannot delete your own admin user account")
	}

	targetUser, err := s.userRepo.GetByID(ctx, targetUserID)
	if err != nil {
		return err
	}
	beforeBytes, _ := json.Marshal(targetUser)

	err = s.userRepo.Delete(ctx, targetUserID)
	if err != nil {
		return err
	}

	s.writeAuditLog(ctx, adminUserID, "user.delete", "user", &targetUserID, beforeBytes, nil)
	return nil
}


// ModerateReview hides or unhides a review.
func (s *AdminService) ModerateReview(ctx context.Context, adminUserID string, reviewID string, isHidden bool) error {
	rev, err := s.reviewRepo.GetByID(ctx, reviewID)
	if err != nil {
		return err
	}
	beforeBytes, _ := json.Marshal(rev)

	err = s.reviewRepo.UpdateHidden(ctx, reviewID, isHidden)
	if err != nil {
		return err
	}

	updatedRev, err := s.reviewRepo.GetByID(ctx, reviewID)
	if err != nil {
		return err
	}
	afterBytes, _ := json.Marshal(updatedRev)

	action := "review.show"
	if isHidden {
		action = "review.hide"
	}
	s.writeAuditLog(ctx, adminUserID, action, "review", &reviewID, beforeBytes, afterBytes)
	return nil
}

// DeleteReview deletes a review by UUID and logs it.
func (s *AdminService) DeleteReview(ctx context.Context, adminUserID string, reviewID string) error {
	rev, err := s.reviewRepo.GetByID(ctx, reviewID)
	if err != nil {
		return err
	}
	beforeBytes, _ := json.Marshal(rev)

	err = s.reviewRepo.Delete(ctx, reviewID)
	if err != nil {
		return err
	}

	s.writeAuditLog(ctx, adminUserID, "review.delete", "review", &reviewID, beforeBytes, nil)
	return nil
}

// ListOrders lists all orders for administration.
func (s *AdminService) ListOrders(ctx context.Context) ([]domain.Order, error) {
	return s.orderRepo.ListAll(ctx)
}

// ListUsers lists all registered users.
func (s *AdminService) ListUsers(ctx context.Context) ([]domain.User, error) {
	return s.userRepo.List(ctx)
}

// ListAllReviews lists all reviews in the system for administrative moderation.
func (s *AdminService) ListAllReviews(ctx context.Context) ([]domain.Review, error) {
	return s.reviewRepo.ListAll(ctx)
}


// BulkUpload parses rows in a loop inside admin_service.go, executes transaction inserts, and logs action BULK_UPLOAD.
func (s *AdminService) BulkUpload(ctx context.Context, adminUserID string, format string, r io.Reader) error {
	var products []domain.Product
	var err error

	if format == "json" {
		products, err = parseJSON(r)
	} else if format == "csv" {
		products, err = parseCSV(r)
	} else {
		return fmt.Errorf("unsupported format: %s", format)
	}
	if err != nil {
		return err
	}

	var inserted []domain.Product
	for _, p := range products {
		if err := s.validateProduct(ctx, &p); err != nil {
			return fmt.Errorf("bulk upload interrupted: failed to validate product '%s': %w", p.Name, err)
		}
		err := s.productRepo.Create(ctx, &p)
		if err != nil {
			return fmt.Errorf("bulk upload interrupted: failed to insert product '%s': %w", p.Name, err)
		}
		inserted = append(inserted, p)

		if s.eventBus != nil {
			event := queue.ProductChangedEvent{
				Action:  "create",
				Product: p,
			}
			if err := s.eventBus.Publish(ctx, "commerce.events", "product.changed", event); err != nil {
				log.Printf("AdminService: Failed to publish product.changed create event for %s during bulk upload: %v", p.ID, err)
			}
		}
	}

	afterBytes, _ := json.Marshal(inserted)
	s.writeAuditLog(ctx, adminUserID, "BULK_UPLOAD", "product", nil, nil, afterBytes)
	return nil
}

func parseJSON(reader io.Reader) ([]domain.Product, error) {
	var products []domain.Product
	err := json.NewDecoder(reader).Decode(&products)
	if err != nil {
		return nil, fmt.Errorf("failed to decode JSON products list: %w", err)
	}
	return products, nil
}

func parseCSV(reader io.Reader) ([]domain.Product, error) {
	csvReader := csv.NewReader(reader)
	header, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV header: %w", err)
	}

	colMap := make(map[string]int)
	for i, h := range header {
		colMap[strings.ToLower(strings.TrimSpace(h))] = i
	}

	var products []domain.Product
	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read CSV record: %w", err)
		}

		getVal := func(key string) string {
			if idx, ok := colMap[key]; ok && idx < len(record) {
				return strings.TrimSpace(record[idx])
			}
			return ""
		}

		name := getVal("name")
		desc := getVal("description")
		price := getVal("price")
		if name == "" || desc == "" || price == "" {
			continue // skip empty rows
		}

		stockStr := getVal("stock_qty")
		if stockStr == "" {
			stockStr = getVal("stock")
		}
		stockQty, _ := strconv.Atoi(stockStr)

		catID := getVal("category_id")
		var catIDPtr *string
		if catID != "" {
			catIDPtr = &catID
		}

		brand := getVal("brand")
		var brandPtr *string
		if brand != "" {
			brandPtr = &brand
		}

		attrMap := make(map[string]any)
		if attrStr := getVal("attributes"); attrStr != "" {
			_ = json.Unmarshal([]byte(attrStr), &attrMap)
		}

		parseFloatPtr := func(key string) *float64 {
			valStr := getVal(key)
			if valStr == "" {
				return nil
			}
			val, err := strconv.ParseFloat(valStr, 64)
			if err != nil {
				return nil
			}
			return &val
		}

		var images []domain.ProductImage
		if imgUrlsStr := getVal("image_urls"); imgUrlsStr != "" {
			urls := strings.Split(imgUrlsStr, ",")
			for _, u := range urls {
				u = strings.TrimSpace(u)
				if u != "" {
					images = append(images, domain.ProductImage{URL: u})
				}
			}
		}

		products = append(products, domain.Product{
			Name:           name,
			Description:    desc,
			Price:          price,
			StockQty:       stockQty,
			CategoryID:     catIDPtr,
			Brand:          brandPtr,
			Attributes:     attrMap,
			WeightMetric:   parseFloatPtr("weight_metric"),
			WidthMetric:    parseFloatPtr("width_metric"),
			HeightMetric:   parseFloatPtr("height_metric"),
			DepthMetric:    parseFloatPtr("depth_metric"),
			WeightImperial: parseFloatPtr("weight_imperial"),
			WidthImperial:  parseFloatPtr("width_imperial"),
			HeightImperial: parseFloatPtr("height_imperial"),
			DepthImperial:  parseFloatPtr("depth_imperial"),
			Images:         images,
		})
	}
	return products, nil
}

// ListShippingMethods lists all shipping methods.
func (s *AdminService) ListShippingMethods(ctx context.Context, adminUserID string) ([]*domain.ShippingMethod, error) {
	return s.shippingRepo.ListAll(ctx)
}

// CreateShippingMethod creates a new shipping method and logs it.
func (s *AdminService) CreateShippingMethod(ctx context.Context, adminUserID string, sm *domain.ShippingMethod) error {
	if sm.Name == "" {
		return fmt.Errorf("%w: name cannot be empty", ErrValidation)
	}
	price, err := strconv.ParseFloat(sm.Price, 64)
	if err != nil || price < 0 {
		return fmt.Errorf("%w: price must be non-negative and valid numeric format", ErrValidation)
	}
	if sm.EstimatedDays <= 0 {
		return fmt.Errorf("%w: estimated days must be greater than 0", ErrValidation)
	}

	err = s.shippingRepo.Create(ctx, sm)
	if err != nil {
		return err
	}
	afterBytes, _ := json.Marshal(sm)
	s.writeAuditLog(ctx, adminUserID, "shipping_method.create", "shipping_method", &sm.ID, nil, afterBytes)
	return nil
}

// UpdateShippingMethod updates a shipping method.
func (s *AdminService) UpdateShippingMethod(ctx context.Context, adminUserID string, sm *domain.ShippingMethod) error {
	if sm.Name == "" {
		return fmt.Errorf("%w: name cannot be empty", ErrValidation)
	}
	price, err := strconv.ParseFloat(sm.Price, 64)
	if err != nil || price < 0 {
		return fmt.Errorf("%w: price must be non-negative and valid numeric format", ErrValidation)
	}
	if sm.EstimatedDays <= 0 {
		return fmt.Errorf("%w: estimated days must be greater than 0", ErrValidation)
	}

	beforeSm, err := s.shippingRepo.GetByID(ctx, sm.ID)
	if err != nil {
		return err
	}
	beforeBytes, _ := json.Marshal(beforeSm)

	err = s.shippingRepo.Update(ctx, sm)
	if err != nil {
		return err
	}

	afterBytes, _ := json.Marshal(sm)
	s.writeAuditLog(ctx, adminUserID, "shipping_method.update", "shipping_method", &sm.ID, beforeBytes, afterBytes)
	return nil
}

// DeleteShippingMethod deletes a shipping method.
func (s *AdminService) DeleteShippingMethod(ctx context.Context, adminUserID string, id string) error {
	beforeSm, err := s.shippingRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	beforeBytes, _ := json.Marshal(beforeSm)

	err = s.shippingRepo.Delete(ctx, id)
	if err != nil {
		return err
	}

	s.writeAuditLog(ctx, adminUserID, "shipping_method.delete", "shipping_method", &id, beforeBytes, nil)
	return nil
}

