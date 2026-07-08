// Package observability handles system telemetry, including initializing and configuring
// OpenTelemetry (OTel) tracer providers and declaring Prometheus metrics.
package observability

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// CheckoutStartedTotal tracks the total number of checkout flows initiated by users/guests.
	// This counter is incremented when the order creation endpoint (POST /api/v1/orders) is hit.
	CheckoutStartedTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "ecommerce_checkout_started_total",
		Help: "Total number of checkout flows started by customers.",
	})

	// PaymentProcessedTotal tracks the total number of processed payment attempts.
	// It is labeled by:
	// - "status": either "success" or "failed" to denote outcome.
	// - "provider": "stripe" (or other payment providers in the future).
	PaymentProcessedTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "ecommerce_payment_processed_total",
		Help: "Total number of payment transactions processed, partitioned by status and payment provider.",
	}, []string{"status", "provider"})

	// OrderProcessingLatency tracks the duration of asynchronous queue processing.
	// It measures the time elapsed from when the payment status consumer picks up the event
	// to when order statuses are updated, stock is decremented, and carts are cleared.
	OrderProcessingLatency = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "ecommerce_order_processing_latency_seconds",
		Help:    "Asynchronous order fulfillment/processing latency in seconds.",
		Buckets: prometheus.DefBuckets, // Uses standard default buckets: .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10
	})

	// --- Business Intelligence (BI) Metrics ---

	// RevenueTotalCents tracks the total revenue accumulated by completed orders.
	RevenueTotalCents = promauto.NewCounter(prometheus.CounterOpts{
		Name: "ecommerce_revenue_total_cents",
		Help: "Total sales revenue in cents.",
	})

	// OrdersCompletedTotal tracks the total count of completed (paid) orders.
	OrdersCompletedTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "ecommerce_orders_completed_total",
		Help: "Total number of successfully completed orders.",
	})

	// RefundedTotalCents tracks the total refunded values in cents.
	RefundedTotalCents = promauto.NewCounter(prometheus.CounterOpts{
		Name: "ecommerce_refunded_total_cents",
		Help: "Total refunded values in cents.",
	})

	// ProductsSoldTotal tracks total quantity of product units sold, segmented by category and product name.
	ProductsSoldTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "ecommerce_products_sold_total",
		Help: "Total number of products sold, partitioned by category and product name.",
	}, []string{"category", "product_name"})

	// --- Product & Customer Experience Metrics ---

	// ReviewsWrittenTotal tracks total reviews created.
	ReviewsWrittenTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "ecommerce_reviews_written_total",
		Help: "Total number of product reviews submitted by users.",
	})

	// ReviewRatingsSum tracks the sum of all rating values to calculate average rating.
	ReviewRatingsSum = promauto.NewCounter(prometheus.CounterOpts{
		Name: "ecommerce_review_ratings_sum",
		Help: "Sum of ratings of all submitted product reviews.",
	})

	// ReviewVotesTotal tracks helpfulness voting on product reviews.
	ReviewVotesTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "ecommerce_review_votes_total",
		Help: "Total number of helpfulness votes cast on reviews, partitioned by vote type (helpful or unhelpful).",
	}, []string{"vote_type"})

	// --- Technical Performance Metrics ---

	// RabbitMQMessagesPublishedTotal tracks publishing rate.
	RabbitMQMessagesPublishedTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "ecommerce_rabbitmq_messages_published_total",
		Help: "Total number of messages published to RabbitMQ, partitioned by exchange and routing key.",
	}, []string{"exchange", "routing_key"})

	// RabbitMQMessagesConsumedTotal tracks consuming rate.
	RabbitMQMessagesConsumedTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "ecommerce_rabbitmq_messages_consumed_total",
		Help: "Total number of messages consumed from RabbitMQ, partitioned by queue and status.",
	}, []string{"queue", "status"})

	// --- Security & Audit Logs Metrics ---

	// Admin2FAFailuresTotal tracks failed admin TOTP entries.
	Admin2FAFailuresTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "ecommerce_admin_2fa_failures_total",
		Help: "Total number of failed administrator 2FA verification attempts.",
	})

	// RateLimiterBlocksTotal tracks rate limiting block events.
	RateLimiterBlocksTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "ecommerce_rate_limiter_blocks_total",
		Help: "Total number of request blocks triggered by IP rate limiting.",
	})
)

// RegisterDBStats registers pgxpool DB metrics and database up gauge.
func RegisterDBStats(pool *pgxpool.Pool) {
	prometheus.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "ecommerce_database_up",
		Help: "Whether the database connection is alive (1 for up, 0 for down).",
	}, func() float64 {
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			return 0
		}
		return 1
	}))

	prometheus.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "go_db_acquired_connections",
		Help: "The number of currently acquired/in-use database connections.",
	}, func() float64 {
		return float64(pool.Stat().AcquiredConns())
	}))
	prometheus.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "go_db_idle_connections",
		Help: "The number of currently idle database connections.",
	}, func() float64 {
		return float64(pool.Stat().IdleConns())
	}))
	prometheus.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "go_db_max_connections",
		Help: "The maximum number of connections allowed in the database pool.",
	}, func() float64 {
		return float64(pool.Stat().MaxConns())
	}))
	prometheus.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "go_db_total_connections",
		Help: "The total number of database connections currently established.",
	}, func() float64 {
		return float64(pool.Stat().TotalConns())
	}))
}
