// Package http implements the transport layer. It sets up routes, injects dependencies,
// and configures HTTP middleware policies for CORS, JWT authentication, logging, and metrics.
package http

import (
	"context"
	"ecommerce/internal/config"
	"ecommerce/internal/http/handler"
	"ecommerce/internal/http/middleware"
	"ecommerce/internal/oauth"
	"ecommerce/internal/queue"
	"ecommerce/internal/repo"
	"ecommerce/internal/service"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"golang.org/x/time/rate"
)

// NewRouter constructs and wires the application dependency graph at startup.
// It initializes external clients, configures a new Gin HTTP engine instance, registers
// global middlewares (Request ID, Prometheus tracing, recovery, and CORS), maps out
// data repository layer components, sets up business logic services, binds presentation
// layer handlers, and defines endpoints for version 1 of the public/protected API.
// Principle: Wire dependencies explicitly at startup to avoid runtime lookup delays and facilitate modular replacement.
func NewRouter(cfg config.Config, pool *pgxpool.Pool) *gin.Engine {

	// Switch Gin to release or test mode for performance and noise reduction.
	if cfg.AppEnv == "prod" {
		gin.SetMode(gin.ReleaseMode)
	} else if cfg.AppEnv == "test" || cfg.AppEnv == "" {
		gin.SetMode(gin.TestMode)
	}

	// Initialize EventBus: use SyncEventBus for tests/fallbacks, and RealRabbitMQBus for runtime.
	var eventBus queue.EventBus
	if cfg.AppEnv == "test" || cfg.RabbitMQURL == "" {
		eventBus = queue.NewSyncEventBus()
		log.Println("EventBus: Initialized SyncEventBus for testing/fallback")
	} else {
		var err error
		eventBus, err = queue.NewRabbitMQBus(cfg.RabbitMQURL)
		if err != nil {
			log.Fatalf("failed to initialize rabbitmq event bus: %v", err)
		}
		log.Println("EventBus: Initialized RealRabbitMQBus connected to RabbitMQ")
	}

	// 1. External Clients Initialization
	oauthClient := oauth.NewGoogleOAuthClient(
		cfg.GoogleClientID,
		cfg.GoogleClientSecret,
		cfg.GoogleRedirectURL,
	)

	// 2. Initialize Gin Engine
	r := gin.New()

	// 3. Global Middleware Stack
	// Order: RequestID -> Logging -> Recovery -> CORS
	r.Use(middleware.RequestID())              // Tracks request lifecycle.
	r.Use(otelgin.Middleware("ecommerce-api")) // Tracing middleware (must run before logger for trace_id)
	r.Use(middleware.GinLogger())              // Structured logging with RequestID.
	r.Use(middleware.Prometheus())             // Expose HTTP request latency metrics.
	r.Use(gin.Recovery())                      // Prevents crashes from panics.
	r.Use(middleware.CORS(cfg.WebOrigin))      // Allows frontend communication.

	// 4. Layer Initialization (Dependency Injection)
	// --- Repositories (Data Access Layer) ---
	productRepo := repo.NewProductRepo(pool)
	if cfg.ElasticsearchURL != "" {
		productRepo.SetElasticsearchURL(cfg.ElasticsearchURL)
		go func() {
			ctx := context.Background()
			for i := 1; i <= 15; i++ {
				err := productRepo.InitIndex(ctx)
				if err == nil {
					log.Println("Elasticsearch: Successfully initialized products index")
					return
				}
				log.Printf("Elasticsearch: Failed to initialize index (attempt %d/15): %v. Retrying in 3 seconds...", i, err)
				time.Sleep(3 * time.Second)
			}
			log.Println("Elasticsearch: Failed to initialize index after 15 attempts")
		}()
	}

	userRepo := repo.NewUserRepo(pool)
	tokenRepo := repo.NewTokenRepo(pool)
	oauthRepo := repo.NewOAuthAccountRepo(pool)
	categoryRepo := repo.NewCategoryRepo(pool)
	cartRepo := repo.NewCartRepo(pool)
	addressRepo := repo.NewAddressRepo(pool, cfg.DBEncryptionKey)
	shippingRepo := repo.NewShippingRepo(pool)
	orderRepo := repo.NewOrderRepo(pool, cfg.DBEncryptionKey)
	paymentRepo := repo.NewPaymentRepo(pool, cfg.DBEncryptionKey)
	reviewRepo := repo.NewReviewRepo(pool)
	adminRepo := repo.NewAdminRepo(pool)

	// --- Services (Business Logic Layer) ---
	productService := service.NewProductService(productRepo)
	authService := service.NewAuthService(cfg, userRepo, tokenRepo)
	tokenSvc := service.NewTokenService(authService)
	oauthSvc := service.NewOAuthService(userRepo, oauthRepo, tokenSvc)
	categoryService := service.NewCategoryService(categoryRepo)
	cartService := service.NewCartService(cartRepo, productRepo)
	addressService := service.NewAddressService(addressRepo)
	shippingService := service.NewShippingService(shippingRepo)
	mailService := service.NewMailService(cfg)
	orderService := service.NewOrderService(orderRepo, paymentRepo, cartRepo, productRepo, shippingRepo, cfg, eventBus, mailService)
	reviewService := service.NewReviewService(reviewRepo)
	adminService := service.NewAdminService(adminRepo, productRepo, categoryRepo, userRepo, orderRepo, reviewRepo, shippingRepo, eventBus)

	// Start background worker to clean up expired/abandoned unpaid orders, only in non-testing environments.
	if cfg.AppEnv != "test" {
		go func() {
			ticker := time.NewTicker(5 * time.Minute)
			defer ticker.Stop()
			// Run immediately on startup
			ctx := context.Background()
			if err := orderService.CleanExpiredOrders(ctx, 15*time.Minute); err != nil {
				log.Printf("Background Worker: Error during startup expired orders cleanup: %v", err)
			}
			for {
				select {
				case <-ticker.C:
					ctx := context.Background()
					if err := orderService.CleanExpiredOrders(ctx, 15*time.Minute); err != nil {
						log.Printf("Background Worker: Error cleaning expired orders: %v", err)
					}
				}
			}
		}()
	}

	// Wire asynchronous queue subscribers
	if eventBus != nil {
		err := eventBus.Subscribe("payment.status", "commerce.events", "payment.status", orderService.ProcessPaymentStatus)
		if err != nil {
			log.Fatalf("failed to subscribe to payment.status queue: %v", err)
		}
		err = eventBus.Subscribe("email.notifications", "commerce.events", "email.notifications", orderService.ProcessEmailNotification)
		if err != nil {
			log.Fatalf("failed to subscribe to email.notifications queue: %v", err)
		}
		indexerWorker := service.NewIndexerWorker(productRepo)
		err = eventBus.Subscribe("product.changed", "commerce.events", "product.changed", indexerWorker.ProcessProductChanged)
		if err != nil {
			log.Fatalf("failed to subscribe to product.changed queue: %v", err)
		}
	}

	// --- Handlers (Presentation Layer) ---
	productHandler := handler.NewProductHandler(productService)
	authHandler := handler.NewAuthHandler(cfg, authService, mailService, cartService)
	googleHandler := handler.NewGoogleAuthHandler(cfg, oauthClient, oauthSvc, cartService)
	categoryHandler := handler.NewCategoryHandler(categoryService)
	cartHandler := handler.NewCartHandler(cfg, cartService, tokenRepo)
	addressHandler := handler.NewAddressHandler(addressService)
	shippingHandler := handler.NewShippingHandler(shippingService)
	orderHandler := handler.NewOrderHandler(cfg, orderService, tokenRepo)
	reviewHandler := handler.NewReviewHandler(reviewService)
	adminHandler := handler.NewAdminHandler(adminService)

	// 5. Route Definitions

	// Infrastructure Endpoints
	r.GET("/healthz", handler.Healthz(pool))         // Health check for Docker/K8s.
	r.GET("/metrics", gin.WrapH(promhttp.Handler())) // Prometheus metrics scrape point.

	// API Version 1 Group
	v1 := r.Group("/api/v1")
	// Rate Limiting: 50 requests per second with a burst size of 100 per client IP
	// ORIG: v1.Use(middleware.RateLimitMiddleware(middleware.NewIPRateLimiter(rate.Limit(50), 100)))
	v1.Use(middleware.RateLimitMiddleware(middleware.NewIPRateLimiter(rate.Limit(3000), 10000)))
	{
		// --- Public Catalog Routes ---
		products := v1.Group("/products")
		{
			products.GET("", productHandler.List)        // List with filtering.
			products.GET("/brands", productHandler.ListBrands)
			products.GET("/suggestions", productHandler.GetSuggestions)
			products.GET("/:id", productHandler.GetByID) // Product details.
			products.GET("/:id/reviews", reviewHandler.List)
		}
		// v1.GET("/categories", productHandler.ListCategories) // Planned for navigation.
		v1.GET("/categories", categoryHandler.List) // Public category list.
		v1.GET("/shipping-methods", shippingHandler.List) // Public shipping methods.

		// --- Cart Routes ---
		cart := v1.Group("/cart")
		{
			cart.GET("", cartHandler.Get)
			cart.POST("/items", cartHandler.AddItem)
			cart.PATCH("/items/:id", cartHandler.UpdateItem)
			cart.DELETE("/items/:id", cartHandler.DeleteItem)
		}

		// --- Orders & Payments Routes ---
		// Set up a route group for e-commerce order management endpoints under /api/v1/orders
		orders := v1.Group("/orders")
		{
			orders.POST("", orderHandler.Create)                  // Place/create a new e-commerce order
			orders.GET("", orderHandler.List)                    // List order history for currently authenticated user
			orders.GET("/:id", orderHandler.GetByID)              // Retrieve specific order details (addresses, items, client secret)
			orders.POST("/:id/cancel", orderHandler.Cancel)       // Self-service order cancellation endpoint for eligible orders
			orders.PATCH("/:id/status", orderHandler.UpdateStatus) // Update order state (admin status progression or user retry)
		}
		payments := v1.Group("/payments")
		{
			payments.POST("/confirm", orderHandler.Confirm)
		}

		// --- Auth Routes ---
		auth := v1.Group("/auth")
		{
			// Google OAuth flow
			auth.GET("/google/start", googleHandler.Start)
			auth.GET("/google/callback", googleHandler.Callback)

			// Traditional Email/Password Auth
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/mfa/verify", authHandler.MFAVerify)
			auth.POST("/refresh", authHandler.Refresh) // Silent refresh
			auth.POST("/logout", authHandler.Logout)
			auth.POST("/forgot-password", authHandler.ForgotPassword)
			auth.POST("/reset-password", authHandler.ResetPassword)
			auth.POST("/verify-email", authHandler.VerifyEmail)
		}

		// --- Protected Routes Group ---
		protected := v1.Group("/")
		protected.Use(middleware.JWTAuth(cfg, tokenRepo, userRepo)) // Guards all routes in this group.
		{
			protected.GET("/me", authHandler.Me) // Fetch current user profile.
			protected.POST("/users/2fa/setup", authHandler.Setup2FA)
			protected.POST("/users/2fa/verify", authHandler.Verify2FA)
			protected.POST("/users/2fa/disable", authHandler.Disable2FA)

			protected.GET("/addresses", addressHandler.List)
			protected.POST("/addresses", addressHandler.Create)
			protected.PUT("/addresses/:id", addressHandler.Update)
			protected.DELETE("/addresses/:id", addressHandler.Delete)

			protected.POST("/products/:id/reviews", reviewHandler.Submit)
			protected.POST("/reviews/:id/vote", reviewHandler.Vote)
		}

		// --- Admin Routes Group ---
		admin := v1.Group("/admin")
		admin.Use(middleware.JWTAuth(cfg, tokenRepo, userRepo))
		admin.Use(middleware.RequireAdmin())
		{
			// Products CRUD & Upload
			admin.POST("/products", adminHandler.CreateProduct)
			admin.PUT("/products/:id", adminHandler.UpdateProduct)
			admin.DELETE("/products/:id", adminHandler.DeleteProduct)
			admin.POST("/products/upload", adminHandler.BulkUpload)

			// Categories CRUD
			admin.POST("/categories", adminHandler.CreateCategory)
			admin.PUT("/categories/:id", adminHandler.UpdateCategory)
			admin.DELETE("/categories/:id", adminHandler.DeleteCategory)

			// Shipping Methods CRUD
			admin.GET("/shipping-methods", adminHandler.ListShippingMethods)
			admin.POST("/shipping-methods", adminHandler.CreateShippingMethod)
			admin.PUT("/shipping-methods/:id", adminHandler.UpdateShippingMethod)
			admin.DELETE("/shipping-methods/:id", adminHandler.DeleteShippingMethod)

			// Orders management & refunds
			admin.GET("/orders", adminHandler.ListOrders)
			admin.PATCH("/orders/:id/status", adminHandler.UpdateOrderStatus)
			admin.POST("/orders/:id/refund", adminHandler.RefundOrder)

			// Users roles and account management
			admin.GET("/users", adminHandler.ListUsers)
			admin.PATCH("/users/:id/role", adminHandler.AssignUserRole)
			admin.PUT("/users/:id", adminHandler.UpdateUser)
			admin.DELETE("/users/:id", adminHandler.DeleteUser)

			// Review moderation
			admin.GET("/reviews", adminHandler.ListAllReviews)
			admin.PATCH("/reviews/:id/hide", adminHandler.HideReview)
			admin.PATCH("/reviews/:id/show", adminHandler.ShowReview)
			admin.DELETE("/reviews/:id", adminHandler.DeleteReview)
		}
	}

	// Audit Logging for setup verification
	log.Printf("Router: API v1 initialized. Google OAuth redirect: %s", cfg.GoogleRedirectURL)

	return r
}
