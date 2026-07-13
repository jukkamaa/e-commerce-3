# 🛒 B2C E-Commerce Platform

A secure, high-performance, and fully observable Business-to-Consumer (B2C) e-commerce platform. The application is built using a modern **Go (Gin) REST API** backend coupled with a **Next.js (React)** frontend, and is containerized using **Docker Compose** alongside an observability stack (Grafana, Prometheus, Loki, Tempo) and developer tools like Mailpit.

> [!NOTE]
> For the complete system architecture, database schema, payment flow diagrams, and detailed security/observability explanations, refer to the System Documentation which is located in **/i-love-shopping2/docs/system_documentation.md**

---

## 📌 Table of Contents

- [🚀 Getting Started (Setup Instructions)](#-getting-started-setup-instructions)
  - [1. Prerequisites](#1-prerequisites)
  - [2. Environment Configuration](#2-environment-configuration)
  - [3. Running the Stack](#3-running-the-stack)
  - [4. Direct Access & Ports](#4-direct-access--ports)
- [🏗️ Tech Stack & Architecture](#-tech-stack--architecture)
  - [Backend (Go API)](#backend-go-api)
  - [Frontend (Next.js)](#frontend-nextjs)
  - [Infrastructure & Operations](#infrastructure--operations)
- [🛍️ Commerce & Order Management Features](#-commerce--order-management-features)
- [🔒 Security Features (Requirement Highlights)](#-security-features-requirement-highlights)
- [📊 Entity Relationship Diagram (ERD)](#-entity-relationship-diagram-erd)
- [📣 RabbitMQ Asynchronous Processing & DLQ Topology](#-rabbitmq-asynchronous-processing--dlq-topology)
  - [RabbitMQ Topology Design](#rabbitmq-topology-design)
  - [Asynchronous Event Routing Flow](#asynchronous-event-routing-flow)
  - [Dead Letter Queue (DLQ) Fallback](#dead-letter-queue-dlq-fallback)
- [🛠️ Database Administration & Utilities](#-database-administration--utilities)
  - [Accessing the Database CLI](#accessing-the-database-cli)
  - [Seeding Catalog Data manually](#seeding-catalog-data-manually)
- [🧪 Running Automated Tests](#-running-automated-tests)
  - [How to Run the Test Suite](#how-to-run-the-test-suite)
  - [Running Specific Tests (Recommended)](#running-specific-tests-recommended)
  - [📈 Running End-to-End Buying and Reviews Simulation](#-running-end-to-end-buying-and-reviews-simulation)
- [🔄 CI/CD Pipeline & Deployment Orchestration](#-cicd-pipeline--deployment-orchestration)
  - [Migration Compatibility Check](#migration-compatibility-check)
  - [Local Safe Deployment & Tag Rotation](#local-safe-deployment--tag-rotation)
  - [Simulating a Failed Deployment and Rollback](#simulating-a-failed-deployment-and-rollback)

---

## 🚀 Getting Started (Setup Instructions)

### 1. Prerequisites
Ensure you have the following installed on your host system:
* **Docker** & **Docker Compose**
* **Go 1.25** (Optional, for host-level unit testing)
* **Node.js 20+** (Optional, for local frontend experiments)

### 2. Environment Configuration
The project loads configurations from a `.env` file located in the root directory. A template has been configured with local development defaults:
* Host database port mapping: `5432` (default PostgreSQL port).
* External reCAPTCHA keys (configured for standard localhost testing).
* **Local Wildcard DNS (nip.io):** To test features like Google OAuth on a local network or multiple devices, a valid domain name is required (Google OAuth redirect URIs do not support bare local IP addresses). The configuration uses `<IP>.nip.io` (e.g., `192.168.1.12.nip.io`) which automatically maps to your local IP address. This allows seamless OAuth callbacks and mobile testing on the same Wi-Fi without manual `/etc/hosts` changes.

### 3. Running the Stack
Launch the application and its sidecars directly using Docker Compose:

```bash
# Start all containers in detached mode and build images
docker compose up --build -d
```

To shut down the stack:
```bash
# Stop containers
docker compose stop

# Stop and remove containers and network
docker compose down
```

### 4. Direct Access & Ports
Once the containers are running, you can access the components at the following local URIs:

   > [!IMPORTANT]
   > Because the certificates are self-signed for local development, you will see a browser warning (e.g. "Your connection is not private") when first accessing the backend or checking out. You must accept/bypass the warning in your browser to allow local secure API requests.
   I recommend to visit `http://localhost:8080` to easily accept the warning.

| Service | Local Address | Description |
| :--- | :--- | :--- |
| **Frontend UI** | `http://localhost:3000` | E-commerce storefront client (Next.js) |
| **API Backend** | `https://localhost:8080` | Go REST API backend (`/healthz` for healthcheck, self-signed TLS warning) |
| **Mailpit UI** | `http://localhost:8025` | Mock inbox capturing SMTP emails (e.g. password resets) |
| **Grafana** | `http://localhost:3002` | Metrics/logs dashboard (default credentials: `admin/admin` skip pswd change) Check dashboards to see visuals. |
| **Prometheus** | `http://localhost:9090` | Relational metrics scraping interface |
| **Loki** | `http://localhost:3100` | Log management API |
| **Tempo** | `http://localhost:3200` | Trace visualization API |

---

## 🏗️ Tech Stack & Architecture

### Backend (Go API)
* **Language & Framework:** Go 1.25, Gin Web Framework.
* **Database Driver:** `pgx` (PostgreSQL connection pool management).
* **Telemetry & Observability:** OpenTelemetry (OTel) for distributed tracing, Prometheus client for custom metrics, structured logging.

### Frontend (Next.js)
* **Framework:** Next.js 14+ (App Router), React, TypeScript.
* **Styling:** Custom Vanilla CSS for clean and highly interactive aesthetics.
* **Integrations:** `react-google-recaptcha` for anti-bot registration security, context-based state management.

### Infrastructure & Operations
* **Database:** PostgreSQL 16.
* **Mail Server:** Mailpit for local SMTP mail capture and testing.
* **Observability Suite:**
  * **Prometheus:** Metrics scraping and alerting.
  * **Loki:** Centralized log aggregation.
  * **Tempo:** Distributed trace storage.
  * **Grafana:** Visual dashboards mapping metrics, logs, and traces.

---

## 🛍️ Commerce & Order Management Features

The platform fully implements robust B2C e-commerce checkout and order processing workflows:

1. **Dual Cart Strategy:** Guest cart details are cached in HTTP-only cookies and merged securely into the PostgreSQL database upon user registration or login, respecting catalog stock levels.
2. **Single-Page Checkout & Separate Billing:** Streamlined address forms validating phone formats, ISO codes, and postal rules, plus a dedicated checkbox and subform to support separate **Billing Addresses**. Saved profile details auto-fill for logged-in users.
3. **Sliding Cart Drawer & Autocomplete:** A global, accessible `CartDrawer` sliding overlay with keyboard trap focus support and quantity/deletion modifiers, combined with single-character autocomplete search triggers.
4. **Secure Stripe Integration (Tokenization):** Utilizes secure Stripe Elements (hosted CardElement iframes) to handle card inputs, ensuring no sensitive cardholder details touch or reside on our application servers.
5. **Resilient Concurrency Safety:** Decrements catalog inventory atomically using database-level checks:
   ```sql
   UPDATE products SET stock_qty = stock_qty - $1 WHERE id = $2 AND stock_qty >= $1;
   ```
   This guarantees that simultaneous checkouts never drop inventory below zero, preventing overselling.
6. **Complete Admin Dashboard Control Panel:** A secure administrative view mapping Products CRUD controls, drag-and-drop CSV/JSON Bulk Import dropper, Orders status manager (SHIPPED/DELIVERED/REFUNDED) with Stripe refund actions, User Role toggles, a User profile edit/lock/delete modal (supporting real-time session lock kill-switches and account deletions), and a fully searchable Review Moderation panel (hiding/approving customer text comments).
7. **Self-Service Order Management:** Provides order history tracking, status transitions, self-service cancellations on unprocessed orders (restoring catalog stock atomically), and payment retries for failed transactions.
8. **Order Filtering & Sorting:** Allows users to filter their order history list by status and sort by placement date (newest first / oldest first) directly within their account dashboard.
9. **Reliable RabbitMQ Queue Architecture:** Connects to RabbitMQ with a Dead Letter Exchange (`commerce.dlx`) and Dead Letter Queue (`commerce.dlq`) routing failures (e.g. SMTP downtimes) via `Nack(requeue=false)` to ensure no events are lost.
10. **Automated Verification:** Verified by a suite of 33 tests (Unit, Integration, and Security) covering cart services, pricing calculations, authentication, review moderation listing, and DLQ routing.
11. **Bulk Catalog Upload:** Admin interface supports uploading structured JSON and CSV files to bulk insert products, verifying schema validations, non-negative stock quantities, positive prices, and category constraints in a single database transaction.

---

## 🔒 Security Features (Requirement Highlights)

The platform is designed with a **secure-by-default** model to prevent common web vulnerabilities:

1. **Memory-Only Access Token Storage (XSS Prevention):** JWT access tokens are kept purely in frontend JavaScript memory (`auth.ts`). They are never stored in `localStorage` or `sessionStorage` to prevent credential leakage via XSS.
2. **Single-Use Refresh Token Rotation:** persistent sessions use HTTP-only, secure, SameSite cookies containing refresh tokens. Every token refresh revokes the old refresh token and issues a new pair.
3. **Automatic Token Reuse Detection:** If an actor attempts to reuse an already-revoked refresh token, the backend detects the breach, immediately invalidates all active sessions for that user, and raises a security alert.
4. **Token Revocation (Logout & Blacklisting):** Immediate access token revocation is handled via a database-backed JWT ID (`jti`) blacklist (`revoked_tokens` table) verified by GIN middleware on every authenticated request.
5. **Anti-Bot Registration CAPTCHA:** User registration forms are protected by Google reCAPTCHA v2 (both client-side rendering and backend validation).
6. **Two-Factor Authentication (2FA/TOTP):** Users can optionally activate TOTP-based 2FA. The backend generates a QR code and securely encrypts the secret key using the application key.
7. **Strict Input Validation & Parameterized Queries:** Robust validation of email formats and password complexity is enforced on both the client and server. Database queries are fully parameterized (using pgx placeholders) to eliminate SQL Injection (SQLi) risks.
8. **Admin RBAC + 2FA Session Checks:** Enforces role-based checks requiring `role: "admin"`. For administrative actions, it requires JWT-embedded `"mfa": true` claims to ensure the specific session has completed 2FA challenge verification. All admin state modifications are logged to `admin_audit_logs` along with context metadata (IP, request trace ID, user agent).
9. **Real-time Session Lock Kill-Switch:** When an admin locks a user account (`is_locked = true`), the backend's `JWTAuth` middleware verifies their status on each request and blocks access immediately.
10. **Local HTTPS & Self-Signed TLS Certificates:** The backend API server enforces encrypted TLS connections (`ListenAndServeTLS`) using self-signed certificates.
   > [!IMPORTANT]
   > Because the certificates are self-signed for local development, you will see a browser warning (e.g. "Your connection is not private") when first accessing the backend or checking out. You must accept/bypass the warning in your browser to allow local secure API requests.

---

## 📊 Entity Relationship Diagram (ERD)

The PostgreSQL schema contains 20 entities managing users, authorization, products, carts, checkout, payments, reviews, and audit logs:

```mermaid
erDiagram
    USERS {
        uuid id PK
        text email UK
        text password_hash
        user_role role
        boolean is_email_verified
        boolean is_verified
        boolean totp_enabled
        text totp_secret_encrypted
        boolean is_locked
        timestamptz created_at
        timestamptz updated_at
    }

    OAUTH_ACCOUNTS {
        uuid id PK
        uuid user_id FK
        text provider
        text provider_user_id
        text access_token_encrypted
        text refresh_token_encrypted
        timestamptz created_at
    }

    REFRESH_TOKENS {
        uuid id PK
        uuid user_id FK
        text token_hash
        timestamptz expires_at
        timestamptz revoked_at
        uuid replaced_by FK
        timestamptz created_at
    }

    PASSWORD_RESETS {
        uuid id PK
        uuid user_id FK
        varchar token_hash
        timestamptz expires_at
        timestamptz created_at
    }

    EMAIL_VERIFICATIONS {
        uuid id PK
        uuid user_id FK
        varchar token_hash
        timestamptz expires_at
        timestamptz created_at
    }

    REVOKED_TOKENS {
        uuid id PK
        text jti UK
        timestamptz expires_at
        timestamptz created_at
    }

    CATEGORIES {
        uuid id PK
        text name
        uuid parent_id FK
    }

    PRODUCTS {
        uuid id PK
        text name
        text description
        numeric price
        int stock_qty
        uuid category_id FK
        text brand
        jsonb attributes
        numeric weight_metric
        numeric width_metric
        numeric height_metric
        numeric depth_metric
        numeric weight_imperial
        numeric width_imperial
        numeric height_imperial
        numeric depth_imperial
        timestamptz created_at
        timestamptz updated_at
    }

    PRODUCT_IMAGES {
        uuid id PK
        uuid product_id FK
        text url
        int sort_order
    }

    CARTS {
        uuid id PK
        uuid user_id FK
        text cart_token UK
        timestamptz created_at
        timestamptz updated_at
    }

    CART_ITEMS {
        uuid id PK
        uuid cart_id FK
        uuid product_id FK
        int qty
        numeric unit_price
        timestamptz created_at
    }

    ORDERS {
        uuid id PK
        uuid user_id FK
        text guest_email
        order_status status
        text currency
        numeric subtotal
        numeric shipping_total
        numeric tax_total
        numeric grand_total
        timestamptz created_at
        timestamptz updated_at
    }

    ORDER_ITEMS {
        uuid id PK
        uuid order_id FK
        uuid product_id FK
        int qty
        numeric unit_price
        timestamptz created_at
    }

    PAYMENTS {
        uuid id PK
        uuid order_id FK
        text provider
        text provider_ref
        payment_status status
        text failure_reason
        timestamptz created_at
        timestamptz updated_at
    }

    ADDRESSES {
        uuid id PK
        uuid user_id FK
        text full_name
        text line1
        text line2
        text city
        text region
        text postal_code
        text country
        text phone
        timestamptz created_at
    }

    ORDER_ADDRESSES {
        uuid order_id PK
        jsonb shipping_address
        jsonb billing_address
    }

    SHIPPING_METHODS {
        uuid id PK
        text name
        numeric price
        int estimated_days
        boolean active
    }

    REVIEWS {
        uuid id PK
        uuid product_id FK
        uuid user_id FK
        int rating
        text title
        text body
        boolean is_hidden
        timestamptz created_at
    }

    REVIEW_VOTES {
        uuid id PK
        uuid review_id FK
        uuid user_id FK
        boolean is_helpful
        timestamptz created_at
    }

    ADMIN_AUDIT_LOGS {
        uuid id PK
        uuid admin_user_id FK
        text action
        text target_type
        uuid target_id
        jsonb before
        jsonb after
        text client_ip
        text user_agent
        text request_id
        timestamptz created_at
    }

    USERS ||--o{ OAUTH_ACCOUNTS : "integrates"
    USERS ||--o{ REFRESH_TOKENS : "authenticates_via"
    USERS ||--o{ PASSWORD_RESETS : "requests"
    USERS ||--o{ EMAIL_VERIFICATIONS : "validates"
    USERS ||--o{ ADDRESSES : "saves"
    USERS ||--o{ CARTS : "owns"
    USERS ||--o{ ORDERS : "places"
    USERS ||--o{ REVIEWS : "writes"
    USERS ||--o{ REVIEW_VOTES : "submits"
    USERS ||--o{ ADMIN_AUDIT_LOGS : "performed_by"

    REFRESH_TOKENS ||--o| REFRESH_TOKENS : "rotated_to"

    CATEGORIES ||--o{ CATEGORIES : "subcategories"
    CATEGORIES ||--o{ PRODUCTS : "groups"
    PRODUCTS ||--o{ PRODUCT_IMAGES : "has"

    CARTS ||--o{ CART_ITEMS : "contains"
    PRODUCTS ||--o{ CART_ITEMS : "added_to"

    ORDERS ||--|| ORDER_ADDRESSES : "delivered_to"
    ORDERS ||--o{ ORDER_ITEMS : "contains"
    PRODUCTS ||--o{ ORDER_ITEMS : "ordered_in"
    ORDERS ||--o{ PAYMENTS : "billed_by"

    PRODUCTS ||--o{ REVIEWS : "evaluated_by"
    REVIEWS ||--o{ REVIEW_VOTES : "receives"
```

---

## 📣 RabbitMQ Asynchronous Processing & DLQ Topology

To build a fault-tolerant, decoupled architecture, all payment state updates and user notification events pass through RabbitMQ.

### RabbitMQ Topology Design

* **Main Exchange:** `commerce.events` (Topic Exchange)
* **Dead Letter Exchange (DLX):** `commerce.dlx` (Fanout Exchange)
* **Queues & Routing Keys:**
  1. `payment.status` queue bound to `commerce.events` with routing key `payment.status` (configured with DLX `commerce.dlx`).
  2. `email.notifications` queue bound to `commerce.events` with routing key `email.notifications` (configured with DLX `commerce.dlx`).
  3. `commerce.dlq` (Dead Letter Queue) bound to `commerce.dlx`.

### Asynchronous Event Routing Flow

```mermaid
flowchart TD
    Exchange["commerce.events (Topic Exchange)"]
    DLX["commerce.dlx (Fanout DLX Exchange)"]
    
    Q_Payment["payment.status (Queue)"]
    Q_Email["email.notifications (Queue)"]
    Q_DLQ["commerce.dlq (Dead Letter Queue)"]
    
    Exchange -->|routing: payment.status| Q_Payment
    Exchange -->|routing: email.notifications| Q_Email
    
    Q_Payment -.->|Process Fails: Nack requeue=false| DLX
    Q_Email -.->|Process Fails: Nack requeue=false| DLX
    
    DLX --> Q_DLQ
```

### Dead Letter Queue (DLQ) Fallback

If consumer processing fails (e.g. database down, SMTP service timeout):
1. The consumer rejects the message via `d.Nack(false, false)`.
2. Since `requeue = false`, RabbitMQ routes the message to the DLX (`commerce.dlx`).
3. The DLX routes the message to the DLQ (`commerce.dlq`) to prevent message loss and allow administration retries.

```mermaid
flowchart LR
    Queue["Active Queue: payment.status"]
    Consumer["API Worker Consumer"]
    DLX_Box["DLX: commerce.dlx"]
    DLQ_Box["DLQ: commerce.dlq"]

    Queue -->|Delivers| Consumer
    Consumer -->|Process Fails| Nack["Nack(requeue=false)"]
    Nack -->|Rerouted by Broker| DLX_Box
    DLX_Box -->|Stores for Audit| DLQ_Box
```

---

## 🛠️ Database Administration & Utilities

### Accessing the Database CLI
Interact directly with the PostgreSQL console inside the running container:
```bash
docker exec -it ecommerce-postgres psql -U app -d app
```

### Seeding Catalog Data manually
Load mock products and electronics categories for testing:
```bash
cat backend/tests/product_test.sql | docker exec -i ecommerce-postgres psql -U app -d app
```

---

## 🧪 Running Automated Tests

The codebase includes a comprehensive battery of tests (Unit, API Integration, and Security/Input Sanitization tests).

Since the production-ready Docker image for the API is built using a secure, minimal `distroless` base, it does not contain the Go compiler or toolchain. Therefore, tests should be run on your host machine while the auxiliary services (database, message queue) run in Docker.

### How to Run the Test Suite:

1. Ensure the Docker containers (especially the PostgreSQL database and RabbitMQ) are running:
   ```bash
   docker compose up -d
   ```

2. Run the tests from the `backend` directory, pointing `POSTGRES_PORT` to the host-mapped port `5432`:
   ```bash
   cd backend
   POSTGRES_PORT=5432 go test -v ./...
   ```

### Running Specific Tests (Recommended)

In Go, all files in a test directory belong to the same package (e.g. `tests`) and share helper functions (like `getEnv` in `product_repo_test.go` or `setupTestRouterAndDBWithMockStripe` in `order_payment_test.go`). 


```bash
cd backend
# Run a single test
POSTGRES_PORT=5432 go test -v ./tests -run TestCart_FullFlow

# Run all tests matching a prefix
POSTGRES_PORT=5432 go test -v ./tests -run TestOrderPayment_
```

---

### 📈 Running End-to-End Buying and Reviews Simulation

To perform large-scale load testing and synthetic traffic simulation that covers registration, catalog browsing, cart operations, order checkout, Stripe payment confirmation, backend confirmation, and product reviews, you can run the custom simulation scripts under `additional_tests/`.

The simulation runs inside a dockerized k6 container and is fully configurable.

> [!IMPORTANT]
> Please note that the backend enforces IP-based rate limiting of 50 requests/second (with a burst limit of 100) per IP. If the tests are run in a way that exceeds this limit (e.g. from multiple terminals or machines), the tests may fail due to rate limiting. This can be adjusted for higher at `router.go` line 177.

> [!IMPORTANT]
> Stripe sandbox limitations: Stripe has limit of ~25 req/sec. Hitting this will cause HTTP 429 error and in backend it will occur HTTP 500.

### 1. Prerequisites & Safeguard
To prevent Google reCAPTCHA from blocking or slowing down high-volume simulated registrations, the simulation runner will automatically:
1. Back up your `.env` to `.env.bak`.
2. Temporarily clear `RECAPTCHA_SECRET` inside `.env`.
3. Restart the backend container (`api`) to apply the change.
4. Run the k6 load script.
5. Restore your original `.env` and restart the backend on exit or termination (via traps).

Ensure the Docker compose stack is running:
```bash
docker compose up -d
```

### 2. Running the Simulation
Execute the runner script `additional_tests/run_simulation.sh`. You can configure the test properties using CLI options:

```bash
# Run with defaults (10 concurrent users, 1 minute duration, 1.0s sleep pacing)
./additional_tests/run_simulation.sh

# Run with custom parameters (15 concurrent users, 2 minutes, 0.5s pacing, 80% buy rate, 90% review rate)
./additional_tests/run_simulation.sh --vus 15 --duration 2m --sleep 0.5 --buy-prob 0.8 --review-prob 0.9
```

Available arguments:
* `-v` or `--vus`: Number of concurrent virtual users (VUs) (Default: `10`)
* `-d` or `--duration`: Test execution duration, e.g., `2m`, `30s` (Default: `1m`)
* `-s` or `--sleep`: Delay in seconds between user actions (Default: `1.0`)
* `-b` or `--buy-prob`: Probability of a VU placing an order (0.0 to 1.0) (Default: `1.0` - always buy)
* `-r` or `--review-prob`: Probability of a VU submitting a review after buying (0.0 to 1.0) (Default: `1.0` - always review)

All submitted reviews will contain a randomized rating (1-5 stars) and randomized 32-character strings for the review title and comment body.

⚙️ **Suggested Configurations (Staying Under 50 RPS)**
| Simulation Goal | Virtual Users (--vus) | Sleep Interval (--sleep) | Estimated RPS | Example Command |
| :--- | :--- | :--- | :--- | :--- |
| Max concurrent users | 150 | 4.5 | ~46 reqs/s | ./additional_tests/run_simulation.sh --vus 150 --sleep 4.5 --duration 10m |
| Balanced (Recommended) | 30 | 1.0 | ~41 reqs/s | ./additional_tests/run_simulation.sh --vus 30 --sleep 1.0 --duration 10m |
| Rapid Iterations | 15 | 0.5 | ~40 reqs/s | ./additional_tests/run_simulation.sh --vus 15 --sleep 0.5 --duration 10m |

⚙️ **If rate limit is increased you can try these configurations**
> You can change rate limit in `router.go` line 177.

These are designed to test application limits (5 second response time limit).

Without Stripe pays (response time **~4,27s**):
```bash
./additional_tests/run_simulation.sh --vus 1000 --sleep 1.0 --duration 2m --buy-prob 0.0 --review-prob 0.0
```

With Stripe ()
```bash
 ./additional_tests/run_simulation.sh --vus 320 --sleep 1.0 --buy-prob 1.0 --duration 2m
 ```

### 3. Observing Metrics in Grafana
While the simulation is running, open Grafana at `http://localhost:3002` (credentials: `admin/admin`):
* **Product & Customer Experience Dashboard**: Observe total reviews written, average product ratings, and review help votes update in real-time.
* **Business Intelligence Dashboard**: Observe simulated sales revenues, order quantities, and category sales volumes grow.
* **Technical Performance Dashboard**: Check request latencies (p95/p99) and API container CPU/Memory utilization.

### 4. Cleaning Up / Reverting Test Data
The simulation registers user emails and guest checkouts with the prefix `sim_user_`. To completely clean up the simulated database entries and restore the products' catalog stock quantities, run:

```bash
./additional_tests/cleanup_simulation.sh
```

This script:
1. Re-increments the product catalog `stock_qty` by summing up all stock decremented by simulated checkouts.
2. Purges all simulated users, reviews, helpfulness votes, payments, orders, addresses, and carts in a single transaction.

---

## 🔄 CI/CD Pipeline & Deployment Orchestration

Automated validation pipelines prevent broken builds and destructive database schemas from reaching users. The configuration supports both GitHub Actions and local execution.

### Migration Compatibility Check
A database migration compatibility check runs automatically as part of the validation pipeline to enforce non-destructive schema changes (e.g. preventing `DROP COLUMN` or `DROP TABLE` statements on `.up.sql` migration scripts).

You can run the checker manually at any time:
```bash
./infra/scripts/lint_migrations.sh
```
If a destructive migration is genuinely required, append the `-- allow-destructive` comment on the SQL line to bypass the check.

### Local Safe Deployment & Tag Rotation
The project includes a local deployment orchestrator that builds the frontend/backend code, manages image rotation, verifies deployment health, and executes automated rollbacks.

To run a safe local release:
```bash
./infra/scripts/deploy.sh
```

This script automates the following workflow:
1. **Validates migrations** via `lint_migrations.sh`.
2. **Runs automated backend test suites**.
3. **Builds new Docker images** with temporary tags (`:deploy-temp`).
4. **Starts new containers** in the background.
5. **Performs smoke health checks** by querying `GET https://localhost:8080/healthz` over TLS.
6. **Rotates and Promotes tags** upon success:
   - Rotates local image tags (retaining the last 3 stable images: `:latest`, `:previous-1`, `:previous-2`).
   - Promotes the new release as `:latest`.
   - Cleans up temporary build files.

### Simulating a Failed Deployment and Rollback
To verify and demonstrate the automated rollback strategy rules:
1. Run the script with the failure simulation flag:
   ```bash
   ./infra/scripts/deploy.sh --simulate-failure
   ```
2. The script will build the release and start the containers while intentionally injecting invalid database connection parameters to the API container.
3. The post-deployment smoke check will fail all 15 attempts.
4. The rollback job will trigger automatically, re-mapping the running container tags to the previous stable release (`:latest`), restoring health immediately.

---

## 📊 Performance Analysis & Load Testing Report

The B2C platform's performance has been evaluated using a custom k6 load testing suite simulating realistic user patterns (browsing catalogs, search queries, cart modifications, checkout steps, Stripe integrations, and review postings). Below is the consolidated analysis report.

### 1. Load Testing (Without Payments - Bypassing Stripe sandbox limits)

To determine pure container and database performance boundaries:

* **500 Concurrent VUs (1s sleep pacing):**
  * **Throughput:** ~369.26 requests/second
  * **Success Rate:** 100% (0 errors out of 43,212 requests)
  * **Latency:** Mean = 378.12 ms, p(90) = 1.23s, p(95) = 1.37s
* **1000 Concurrent VUs (1s sleep pacing):**
  * **Throughput:** ~541.75 requests/second
  * **Success Rate:** 100% (0 errors out of 64,029 requests)
  * **Latency:** Mean = 871.47 ms, p(90) = 2.89s, p(95) = 3.14s
* **1500 Concurrent VUs (Saturation threshold):**
  * **Throughput:** ~628.48 requests/second
  * **Success Rate:** 100% (0 errors out of 76,161 requests)
  * **Latency:** Mean = 1.37s, p(90) = 2.65s, p(95) = 3.16s, Max = 6.44s

> [!NOTE]
> **Bottleneck Identification:** Scaling past 1,000 VUs saturates the API CPU allocations and connection pools, leading to queuing delays. Median values increase from ~61ms (1,000 VUs) to ~1.51s (1,500 VUs).

### 2. Load Testing (With Stripe Payments enabled)

Due to foreign network latency and rate-limits of the external Stripe Sandbox:

* **100 VUs (Stripe Enabled):**
  * **Success Rate:** 97.88% (Stripe Sandbox latency overhead causes 2.11% rate-limit rejections)
  * **Latency:** Mean = 216.18 ms, p(90) = 1.01s, p(95) = 1.08s
* **250 VUs (Stripe Enabled):**
  * **Success Rate:** 90.57% (9.42% error rate, mostly HTTP 429 / 500 from Stripe API saturation)
  * **Latency:** Mean = 195.87 ms, p(90) = 521.85ms, p(95) = 1.03s
* **400 VUs (Stripe Enabled):**
  * **Success Rate:** 86.98% (Stripe timeouts increase, error rate reaches 13.01%)
  * **Latency:** Mean = 358.54 ms, p(90) = 755.78ms, p(95) = 1.05s

> [!IMPORTANT]
> **External Payment Threshold:** The critical user saturation threshold when payments are enabled is **~310 VUs**. Beyond this point, response times exceed 5.0 seconds due to Stripe's strict sandbox API limit (~25 req/sec).

### 3. Key Technical Bottlenecks & Solutions
1. **Stripe API Latency:** External mock payments block thread runners. *Solution:* Migrate to Stripe Webhook queue buffers or use a local payment simulator for isolation testing.
2. **Database Connection Saturation:** High request concurrency queues DB resources. *Solution:* Implement Redis cache layers for static category trees and products.