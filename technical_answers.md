# Student can explain CIA (Confidentiality, Integrity, Availability) principles.

## Confidentiality (Data Privacy & Encryption)

Confidentiality ensures that sensitive data is accessible only to authorized entities and remains encrypted at-rest and protected against database exposures.
*   **User Passwords Hashing (Bcrypt):** Plain-text passwords are never stored. The system hashes user credentials using the Bcrypt algorithm with a default work factor cost ($10$) via /backend/internal/util/**password.go**.

```go
// From backend/internal/util/password.go
func HashPassword(plain string) (string, error) {
    hashBytes, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
    if err != nil {
        return "", err
    }
    return string(hashBytes), nil
}
```
*   **Application-Level AES-256-GCM Encryption:** Sensitive PII (Personally Identifiable Information), shipping addresses, and billing objects (e.g., card networks, Stripe provider references) are encrypted using authenticated symmetric encryption (AES-256-GCM) with a 256-bit key before database serialization. Nonces are securely generated and prepended to the ciphertext.
*   **Crypto Helpers:** Located in backend/internal/util/**crypto.go** #L17-L39:
    ```go
    // From backend/internal/util/crypto.go
    func Encrypt(plainText string, key []byte) (string, error) {
        if len(key) != 32 {
            return "", errors.New("key must be exactly 32 bytes")
        }
        block, err := aes.NewCipher(key)
        if err != nil { return "", err }
        gcm, err := cipher.NewGCM(block)
        if err != nil { return "", err }
        nonce := make([]byte, gcm.NonceSize())
        if _, err := io.ReadFull(rand.Reader, nonce); err != nil { return "", err }
        cipherText := gcm.Seal(nonce, nonce, []byte(plainText), nil)
        return base64.StdEncoding.EncodeToString(cipherText), nil
    }
    ```
*   **Repository Integration Example:** In backend/internal/repo/**payment_repo.go** #L30-L60, the provider ref and card metadata are automatically encrypted during inserts:
    ```go
    // From backend/internal/repo/payment_repo.go
    if p.ProviderRef != nil && *p.ProviderRef != "" {
        enc, err := util.Encrypt(*p.ProviderRef, r.encryptionKey)
        if err != nil { return "", err }
        encProviderRef = &enc
    }
    ```

## Integrity (Data Trust & Control)
Integrity protects state operations and data against unauthorized modifications, tampered inputs, or corrupt migrations.
*   **Role-Based Access Control & 2FA Middleware:** Admin endpoints require the user to hold the `admin` role and have verified their MFA (TOTP) status. This check is performed via the `RequireAdmin()` middleware in backend/internal/http/middleware/**admin.go** #L9-L35:
```go
// From backend/internal/http/middleware/admin.go
func RequireAdmin() gin.HandlerFunc {
    return func(c *gin.Context) {
        role, existsRole := c.Get("role")
        mfaVerified, existsMFA := c.Get("mfa_verified")
        if !existsRole || role != "admin" {
            c.JSON(http.StatusForbidden, gin.H{"error": "forbidden: administrator access required"})
            c.Abort()
            return
        }
        if !existsMFA || mfaVerified != true {
            c.JSON(http.StatusForbidden, gin.H{
                "error": "2FA setup required. Please enable and verify TOTP 2FA in your account settings.",
            })
            c.Abort()
            return
        }
        c.Next()
    }
}
```
*   **Strict Regex Input Validation:** All input payloads (emails, phone numbers, postal codes, and country codes) are strictly validated before persisting or processing. Lookups are defined in backend/internal/util/**validate.go**:
```go
// From backend/internal/util/validate.go
var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
var phoneFormat = regexp.MustCompile(`^\+?[0-9\s\-\(\)]+$`)
var postalCodeFI = regexp.MustCompile(`^\d{5}$`)
```

## Availability (System Resilience & Performance)
Availability guarantees the system remains responsive to legitimate clients, resilient under load, and free from blocking synchronous operations.
*   **Token Bucket Rate Limiting:** Prevents denial-of-service (DoS) and brute-force attempts by enforcing rate limits per client IP. Implemented in backend/internal/http/middleware/**rate_limit.go**:
```go
// From backend/internal/http/middleware/rate_limit.go
func RateLimitMiddleware(limiter *IPRateLimiter) gin.HandlerFunc {
    return func(c *gin.Context) {
        ip := c.ClientIP()
        lim := limiter.GetLimiter(ip)
        if !lim.Allow() {
            observability.RateLimiterBlocksTotal.Inc()
            c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
                "error": "Rate limit exceeded. Please try again later.",
            })
            return
        }
        c.Next()
    }
}
```
*   **Asynchronous Message Workers (RabbitMQ):** Non-blocking tasks (like sending transaction emails or inventory checks) are offloaded onto RabbitMQ topic queues. The connection relies on persistent channel delivery modes and OpenTelemetry trace propagation to handle events reliably without bottlenecking HTTP endpoints. Implemented in backend/internal/queue/**rabbitmq.go** #L231-L263:
```go
// From backend/internal/queue/rabbitmq.go
func (b *RealRabbitMQBus) Publish(ctx context.Context, exchange string, routingKey string, payload any) error {
    body, err := json.Marshal(payload)
    if err != nil { return fmt.Errorf("failed to marshal publish payload: %w", err) }
    headers := make(amqp.Table)
    otel.GetTextMapPropagator().Inject(ctx, AMQPHeaderCarrier(headers))
    err = b.channel.PublishWithContext(
        ctx, exchange, routingKey, false, false,
        amqp.Publishing{
            Headers:      headers,
            ContentType:  "application/json",
            Body:         body,
            DeliveryMode: amqp.Persistent,
        },
    )
    return err
}
```

---

# Student can explain the importance of semantic HTML for accessibility.
*   **Detailed Explanation Guide:**
    Semantic HTML uses markup tags that carry structural meaning (such as `<nav>`, `<main>`, `<footer>`, `<header>`) rather than generic visual wrappers like `<div>` or `<span>`. This practice is a critical requirement for a high-quality web experience.

    ## 1. Accessibility (a11y) & Screen Readers
    *   Screen readers and assistive technologies build an **Accessibility Tree** of the document structure based on semantic HTML.
    *   Semantic tags act as **Document Landmarks**. Screen reader users can bypass repetitive navigation links (e.g. using a "Skip to Content" link or skipping directly to the `<main>` tag) to reach the primary content instantly.
    *   Interactive elements (like `<a>` or `<button>`) receive default keyboard focus handlers and appropriate ARIA roles automatically, eliminating custom focus-management hacks.

    ## 2. Search Engine Optimization (SEO)
    *   Search engine web crawlers (like Googlebot) read the semantic structure to determine what content is structural navigation, what is peripheral footer details, and what is the primary body content (inside `<main>`).
    *   Proper header hierarchies (only one `<h1>` per page, followed sequentially by `<h2>`, `<h3>`, etc.) signal content hierarchy, boosting keyword search relevance.

    ## Codebase Implementation Examples

    *   **Main Page Wrapper:** The system layout wraps page content inside `<main>` and structural components. Implemented in /frontend/app/**layout.tsx** #L50-L72:
        ```tsx
        // From frontend/app/layout.tsx
        export default function RootLayout({
          children,
        }: Readonly<{
          children: React.ReactNode;
        }>) {
          return (
            <html lang="en">
              <body className="...">
                <AuthProvider>
                  <CartProvider>
                    <Navbar />
                    <main className="flex-grow">
                      {children}
                    </main>
                    <Footer />
                  </CartProvider>
                </AuthProvider>
              </body>
            </html>
          );
        }
        ```

    *   **Header Navigation Landmark:** The main menu bar uses a `<nav>` container to expose layout links to screen readers. Implemented in /frontend/components/**Navbar.tsx** #L70-L84:
        ```tsx
        // From frontend/components/Navbar.tsx
        return (
            <>
                <nav className="bg-white border-b border-gray-200 sticky top-0 z-50">
                    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
                        {/* Desktop and Mobile navigation layout container */}
        ```

    *   **Footer Page Delineator:** The bottom links are contained within a `<footer>` element. Implemented in frontend/components/**Footer.tsx** #L3-L8:
        ```tsx
        // From frontend/components/Footer.tsx
        export default function Footer() {
          const currentYear = new Date().getFullYear();

          return (
            <footer className="bg-white border-t border-gray-200 mt-auto">
              <div className="max-w-7xl mx-auto py-10 px-4 sm:px-6 lg:px-8">
        ```

---

# Student can explain their approach to testing, integration of automated and usage of manual tests throughout the development process.
*   **Detailed Explanation Guide:**
I use a hybrid testing pipeline to ensure robustness, performance stability, and security compliance across the service.

## 1. Automated Unit & Service-Level Tests
These tests isolate individual domain functions, business logic, calculations, and utility helpers. They execute fast without needing database connections or network IO.
*   **Logic Verified:** Subtotal sums, tax computations ($20\%$), shipping fees, and grand total calculations.
*   **Implementation Example:** Located in /backend/tests/**order_calc_test.go** #L96-L141:
```go
// From backend/tests/order_calc_test.go
// Set up guest cart
guestToken := "order-calc-test-token-" + uuid.New().String()
_, activeToken, _, err := cartSvc.AddCartItem(ctx, nil, &guestToken, p1ID, 2) // 2 * 15.00 = 30.00
_, _, _, err = cartSvc.AddCartItem(ctx, nil, &activeToken, p2ID, 1)            // 1 * 22.50 = 22.50

// Create order and calculate pricing
order, _, err := orderSvc.CreateOrder(
    ctx, nil, &activeToken, "calc-test@example.com", shippingAddr, billingAddr, shipMethodID,
)

// Assertions
if order.Subtotal != "52.50" {
    t.Errorf("Expected Subtotal '52.50', got %q", order.Subtotal)
}
if order.ShippingTotal != "8.50" {
    t.Errorf("Expected ShippingTotal '8.50', got %q", order.ShippingTotal)
}
```

## 2. API & Database Integration Tests
These tests initialize real database connections (using local or Docker-hosted PostgreSQL test containers) and register mock backends for external services (like Stripe API requests) to run end-to-end endpoint tests.
*   **Logic Verified:** Router handlers, authentication endpoints, RBAC middleware checks, and review operations.
*   **Implementation Example:** Located in /backend/tests/**api_integration_test.go** #L41-L57:
```go
// From backend/tests/api_integration_test.go
// 1. Test GET /healthz
t.Run("GET /healthz", func(t *testing.T) {
    w := httptest.NewRecorder()
    req, _ := http.NewRequest("GET", "/healthz", nil)
    router.ServeHTTP(w, req)

    if w.Code != http.StatusOK {
        t.Errorf("Expected status 200, got %d", w.Code)
    }
    var resp map[string]string
    if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
        t.Fatalf("Failed to parse response: %v", err)
    }
})
```

## 3. Manual Verification & Accessibility Checks
Used to guarantee visual fidelity, text scale responsiveness, forms/layouts accessibility, and screen reader structures.
*   **Validation Items:** Keyboard tab-focus patterns, text scaling up to 200% zoom levels without clipping, and proper HTML5 layout landmark tags (`<main>`, `<header>`, `<nav>`).

## 4. Load & Stress Tests (k6)
Synthetic profiles stress-test HTTP endpoints under load to ensure response availability, measure latency under multi-user access, and assert performance SLAs.
*   **SLA Asserts:** 90% of requests must complete under 2 seconds; error rates must remain under 5%.
*   **Configuration Example:** Located in /infra/scripts/**load_test.js** #L4-L18:
```javascript
// From infra/scripts/load_test.js
export const options = {
    stages: [
    { duration: '30s', target: 50 }, // Ramp-up to 50 concurrent users
    { duration: '1m', target: 50 },  // Maintain load at 50 users
    { duration: '30s', target: 0 },  // Ramp-down
    ],
    thresholds: {
    http_req_duration: ['p(90)<2000'], // 90% of requests complete within 2s
    http_req_failed: ['rate<0.05'],    // Error rate < 5% under load
    },
    insecureSkipTLSVerify: true,
};
```

---