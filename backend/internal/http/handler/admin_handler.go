package handler

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"strings"

	"ecommerce/internal/domain"
	"ecommerce/internal/service"
	"github.com/gin-gonic/gin"
)

// AdminHandler handles HTTP requests for admin operations.
type AdminHandler struct {
	svc *service.AdminService
}

// NewAdminHandler constructs a new AdminHandler.
func NewAdminHandler(svc *service.AdminService) *AdminHandler {
	return &AdminHandler{svc: svc}
}

// buildRequestContext maps request metadata from Gin context into standard Go context.
func buildRequestContext(c *gin.Context) context.Context {
	ctx := c.Request.Context()
	ctx = context.WithValue(ctx, "client_ip", c.ClientIP())
	ctx = context.WithValue(ctx, "user_agent", c.GetHeader("User-Agent"))
	if rid, exists := c.Get("request_id"); exists {
		if ridStr, ok := rid.(string); ok {
			ctx = context.WithValue(ctx, "request_id", ridStr)
		}
	}
	return ctx
}

// getAdminUserID extracts user_id from Gin context set by JWTAuth.
func getAdminUserID(c *gin.Context) string {
	if val, ok := c.Get("user_id"); ok {
		if s, ok := val.(string); ok {
			return s
		}
	}
	return ""
}

// CreateProduct handles POST `/api/v1/admin/products`.
func (h *AdminHandler) CreateProduct(c *gin.Context) {
	var p domain.Product
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	ctx := buildRequestContext(c)
	adminUserID := getAdminUserID(c)

	err := h.svc.CreateProduct(ctx, adminUserID, &p)
	if err != nil {
		if errors.Is(err, service.ErrValidation) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, p)
}

// UpdateProduct handles PUT `/api/v1/admin/products/:id`.
func (h *AdminHandler) UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	var p domain.Product
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	p.ID = id

	ctx := buildRequestContext(c)
	adminUserID := getAdminUserID(c)

	err := h.svc.UpdateProduct(ctx, adminUserID, &p)
	if err != nil {
		if err == domain.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
			return
		}
		if errors.Is(err, service.ErrValidation) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, p)
}

// DeleteProduct handles DELETE `/api/v1/admin/products/:id`.
func (h *AdminHandler) DeleteProduct(c *gin.Context) {
	id := c.Param("id")
	ctx := buildRequestContext(c)
	adminUserID := getAdminUserID(c)

	err := h.svc.DeleteProduct(ctx, adminUserID, id)
	if err != nil {
		if err == domain.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "product deleted successfully"})
}

// BulkUpload handles POST `/api/v1/admin/products/upload`.
func (h *AdminHandler) BulkUpload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing file in multipart request"})
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	var format string
	if ext == ".json" {
		format = "json"
	} else if ext == ".csv" {
		format = "csv"
	} else {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported file type, only JSON or CSV permitted"})
		return
	}

	uploadedFile, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open uploaded file"})
		return
	}
	defer uploadedFile.Close()

	ctx := buildRequestContext(c)
	adminUserID := getAdminUserID(c)

	err = h.svc.BulkUpload(ctx, adminUserID, format, uploadedFile)
	if err != nil {
		if errors.Is(err, service.ErrValidation) || strings.Contains(err.Error(), "validation error") {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "bulk upload completed successfully"})
}

// CreateCategory handles POST `/api/v1/admin/categories`.
func (h *AdminHandler) CreateCategory(c *gin.Context) {
	var cat domain.Category
	if err := c.ShouldBindJSON(&cat); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	ctx := buildRequestContext(c)
	adminUserID := getAdminUserID(c)

	err := h.svc.CreateCategory(ctx, adminUserID, &cat)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, cat)
}

// UpdateCategory handles PUT `/api/v1/admin/categories/:id`.
func (h *AdminHandler) UpdateCategory(c *gin.Context) {
	id := c.Param("id")
	var cat domain.Category
	if err := c.ShouldBindJSON(&cat); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	cat.ID = id

	ctx := buildRequestContext(c)
	adminUserID := getAdminUserID(c)

	err := h.svc.UpdateCategory(ctx, adminUserID, &cat)
	if err != nil {
		if err == domain.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "category not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, cat)
}

// DeleteCategory handles DELETE `/api/v1/admin/categories/:id`.
func (h *AdminHandler) DeleteCategory(c *gin.Context) {
	id := c.Param("id")
	ctx := buildRequestContext(c)
	adminUserID := getAdminUserID(c)

	err := h.svc.DeleteCategory(ctx, adminUserID, id)
	if err != nil {
		if err == domain.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "category not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "category deleted successfully"})
}

// ListOrders handles GET `/api/v1/admin/orders`.
func (h *AdminHandler) ListOrders(c *gin.Context) {
	ctx := buildRequestContext(c)
	orders, err := h.svc.ListOrders(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, orders)
}

// UpdateOrderStatus handles PATCH `/api/v1/admin/orders/:id/status`.
func (h *AdminHandler) UpdateOrderStatus(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	ctx := buildRequestContext(c)
	adminUserID := getAdminUserID(c)

	err := h.svc.UpdateOrderStatus(ctx, adminUserID, id, req.Status)
	if err != nil {
		if err == domain.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "order status updated successfully"})
}

// RefundOrder handles POST `/api/v1/admin/orders/:id/refund`.
func (h *AdminHandler) RefundOrder(c *gin.Context) {
	id := c.Param("id")
	ctx := buildRequestContext(c)
	adminUserID := getAdminUserID(c)

	err := h.svc.RefundOrder(ctx, adminUserID, id)
	if err != nil {
		if err == domain.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "order refunded successfully"})
}

// ListUsers handles GET `/api/v1/admin/users`.
func (h *AdminHandler) ListUsers(c *gin.Context) {
	ctx := buildRequestContext(c)
	users, err := h.svc.ListUsers(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, users)
}

// AssignUserRole handles PATCH `/api/v1/admin/users/:id/role`.
func (h *AdminHandler) AssignUserRole(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Role string `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	ctx := buildRequestContext(c)
	adminUserID := getAdminUserID(c)

	err := h.svc.AssignUserRole(ctx, adminUserID, id, req.Role)
	if err != nil {
		if err == domain.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "user role updated successfully"})
}

// UpdateUser handles PUT `/api/v1/admin/users/:id`.
func (h *AdminHandler) UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Email    string `json:"email" binding:"required,email"`
		Role     string `json:"role" binding:"required"`
		IsLocked bool   `json:"is_locked"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	ctx := buildRequestContext(c)
	adminUserID := getAdminUserID(c)

	err := h.svc.UpdateUser(ctx, adminUserID, id, req.Email, req.Role, req.IsLocked)
	if err != nil {
		if err == domain.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "user updated successfully"})
}

// DeleteUser handles DELETE `/api/v1/admin/users/:id`.
func (h *AdminHandler) DeleteUser(c *gin.Context) {
	id := c.Param("id")
	ctx := buildRequestContext(c)
	adminUserID := getAdminUserID(c)

	err := h.svc.DeleteUser(ctx, adminUserID, id)
	if err != nil {
		if err == domain.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "user deleted successfully"})
}


// HideReview handles PATCH `/api/v1/admin/reviews/:id/hide`.
func (h *AdminHandler) HideReview(c *gin.Context) {
	id := c.Param("id")
	ctx := buildRequestContext(c)
	adminUserID := getAdminUserID(c)

	err := h.svc.ModerateReview(ctx, adminUserID, id, true)
	if err != nil {
		if err == domain.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "review not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "review hidden successfully"})
}

// ShowReview handles PATCH `/api/v1/admin/reviews/:id/show`.
func (h *AdminHandler) ShowReview(c *gin.Context) {
	id := c.Param("id")
	ctx := buildRequestContext(c)
	adminUserID := getAdminUserID(c)

	err := h.svc.ModerateReview(ctx, adminUserID, id, false)
	if err != nil {
		if err == domain.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "review not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "review shown successfully"})
}

// DeleteReview handles DELETE `/api/v1/admin/reviews/:id`.
func (h *AdminHandler) DeleteReview(c *gin.Context) {
	id := c.Param("id")
	ctx := buildRequestContext(c)
	adminUserID := getAdminUserID(c)

	err := h.svc.DeleteReview(ctx, adminUserID, id)
	if err != nil {
		if err == domain.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "review not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "review deleted successfully"})
}

// ListAllReviews handles GET `/api/v1/admin/reviews`.
func (h *AdminHandler) ListAllReviews(c *gin.Context) {
	ctx := buildRequestContext(c)
	reviews, err := h.svc.ListAllReviews(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, reviews)
}

// ListShippingMethods handles GET `/api/v1/admin/shipping-methods`.
func (h *AdminHandler) ListShippingMethods(c *gin.Context) {
	ctx := buildRequestContext(c)
	adminUserID := getAdminUserID(c)

	methods, err := h.svc.ListShippingMethods(ctx, adminUserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, methods)
}

// CreateShippingMethod handles POST `/api/v1/admin/shipping-methods`.
func (h *AdminHandler) CreateShippingMethod(c *gin.Context) {
	var sm domain.ShippingMethod
	if err := c.ShouldBindJSON(&sm); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	ctx := buildRequestContext(c)
	adminUserID := getAdminUserID(c)

	err := h.svc.CreateShippingMethod(ctx, adminUserID, &sm)
	if err != nil {
		if errors.Is(err, service.ErrValidation) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, sm)
}

// UpdateShippingMethod handles PUT `/api/v1/admin/shipping-methods/:id`.
func (h *AdminHandler) UpdateShippingMethod(c *gin.Context) {
	id := c.Param("id")
	var sm domain.ShippingMethod
	if err := c.ShouldBindJSON(&sm); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	sm.ID = id

	ctx := buildRequestContext(c)
	adminUserID := getAdminUserID(c)

	err := h.svc.UpdateShippingMethod(ctx, adminUserID, &sm)
	if err != nil {
		if err == domain.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "shipping method not found"})
			return
		}
		if errors.Is(err, service.ErrValidation) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, sm)
}

// DeleteShippingMethod handles DELETE `/api/v1/admin/shipping-methods/:id`.
func (h *AdminHandler) DeleteShippingMethod(c *gin.Context) {
	id := c.Param("id")
	ctx := buildRequestContext(c)
	adminUserID := getAdminUserID(c)

	err := h.svc.DeleteShippingMethod(ctx, adminUserID, id)
	if err != nil {
		if err == domain.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "shipping method not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "shipping method deleted successfully"})
}


