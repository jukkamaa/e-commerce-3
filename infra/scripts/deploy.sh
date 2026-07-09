#!/usr/bin/env bash
# deployment and rollback orchestrator script.
# This script automates migration checks, image builds, docker tag rotation,
# post-deployment smoke checks, and automated rollbacks on failure.

set -euo pipefail

# Navigate to project root
cd "$(dirname "$0")/../.."

# Load environment variables from .env
ENV_FILE=".env"
if [ -f "$ENV_FILE" ]; then
  set -a
  source "$ENV_FILE"
  set +a
else
  echo "❌ Error: .env file not found at project root."
  exit 1
fi

API_PORT="${API_PORT:-8080}"
DB_HOST_ENV="postgres"
SIMULATE_FAILURE=0

# Parse arguments
for arg in "$@"; do
  case $arg in
    --simulate-failure)
      SIMULATE_FAILURE=1
      DB_HOST_ENV="invalid-host-to-simulate-failure"
      shift
      ;;
  esac
done

echo "=========================================================="
echo "🚀 Starting Automated Deployment Pipeline..."
echo "=========================================================="

# ------------------------------------------------------------------
# STEP 1: Run Migration Linter
# ------------------------------------------------------------------
echo "🔍 Step 1: Validating database migrations..."
if ! ./infra/scripts/lint_migrations.sh; then
  echo "❌ Deployment aborted: Destructive/invalid migrations detected."
  exit 1
fi

# ------------------------------------------------------------------
# STEP 2: Run Backend Tests
# ------------------------------------------------------------------
echo "🧪 Step 2: Running backend test suite..."
if ! (cd backend && DB_HOST=localhost go test ./...); then
  echo "❌ Deployment aborted: Backend tests failed."
  exit 1
fi
echo "✅ All backend tests passed!"

# ------------------------------------------------------------------
# STEP 3: Build new images with temp tags
# ------------------------------------------------------------------
echo "📦 Step 3: Building container images (temp tag)..."
API_IMAGE_TAG=deploy-temp FRONTEND_IMAGE_TAG=deploy-temp docker compose build api frontend

# ------------------------------------------------------------------
# STEP 4: Deploy the new image version
# ------------------------------------------------------------------
echo "🚢 Step 4: Deploying new release (temp tag)..."
if [ $SIMULATE_FAILURE -eq 1 ]; then
  echo "⚠️ Simulation Mode: Injecting invalid DB_HOST to trigger failure."
fi

# Ensure all supporting stack dependencies (like RabbitMQ, Elasticsearch, etc.) are up and running
echo "🔌 Ensuring all supporting sidecar services are running..."
docker compose up -d

# Start the new containers using deploy-temp tags
API_IMAGE_TAG=deploy-temp FRONTEND_IMAGE_TAG=deploy-temp DB_HOST=$DB_HOST_ENV docker compose up -d api frontend

# ------------------------------------------------------------------
# STEP 5: Smoke Checks
# ------------------------------------------------------------------
echo "🩺 Step 5: Initiating post-deployment smoke health checks..."
SMOKE_URL="https://localhost:${API_PORT}/healthz"
MAX_ATTEMPTS=15
ATTEMPT=0
SUCCESS=0

echo "Querying: $SMOKE_URL"

while [ $ATTEMPT -lt $MAX_ATTEMPTS ]; do
  ATTEMPT=$((ATTEMPT + 1))
  echo -n "   Attempt $ATTEMPT/$MAX_ATTEMPTS... "
  
  # Fetch healthz endpoint status code
  HTTP_STATUS=$(curl -k -s -o /dev/null -w "%{http_code}" "$SMOKE_URL" || echo "000")
  
  if [ "$HTTP_STATUS" == "200" ]; then
    echo "HEALTHY (200 OK)"
    SUCCESS=1
    break
  else
    echo "UNHEALTHY ($HTTP_STATUS)"
    sleep 2
  fi
done

# ------------------------------------------------------------------
# STEP 6: Release Decision (Promotion or Rollback)
# ------------------------------------------------------------------
if [ $SUCCESS -eq 1 ]; then
  echo "=========================================================="
  echo "🎉 Smoke checks passed! Promoting release and updating tags..."
  echo "=========================================================="
  
  # Manage Tag Retention: Keep the last 3 stable images
  # Rotation: previous-1 -> previous-2, latest -> previous-1, deploy-temp -> latest
  
  # Backend
  if docker image inspect ecommerce-api:previous-1 >/dev/null 2>&1; then
    echo "🔄 Rotating backend: previous-1 -> previous-2"
    docker tag ecommerce-api:previous-1 ecommerce-api:previous-2
  fi
  if docker image inspect ecommerce-api:latest >/dev/null 2>&1; then
    echo "🔄 Rotating backend: latest -> previous-1"
    docker tag ecommerce-api:latest ecommerce-api:previous-1
  fi
  echo "🔄 Promoting backend: deploy-temp -> latest"
  docker tag ecommerce-api:deploy-temp ecommerce-api:latest

  # Frontend
  if docker image inspect ecommerce-frontend:previous-1 >/dev/null 2>&1; then
    echo "🔄 Rotating frontend: previous-1 -> previous-2"
    docker tag ecommerce-frontend:previous-1 ecommerce-frontend:previous-2
  fi
  if docker image inspect ecommerce-latest >/dev/null 2>&1; then
    # Note: frontend tag is ecommerce-frontend:latest
    echo "🔄 Rotating frontend: latest -> previous-1"
    docker tag ecommerce-frontend:latest ecommerce-frontend:previous-1
  fi
  echo "🔄 Promoting frontend: deploy-temp -> latest"
  docker tag ecommerce-frontend:deploy-temp ecommerce-frontend:latest

  # Re-target the running containers to 'latest'
  echo "🔄 Re-targeting active stack to 'latest'..."
  API_IMAGE_TAG=latest FRONTEND_IMAGE_TAG=latest DB_HOST=postgres docker compose up -d api frontend

  # Clean up temp tags
  docker rmi ecommerce-api:deploy-temp ecommerce-frontend:deploy-temp >/dev/null 2>&1 || true

  echo "✅ Release complete! Version successfully deployed."
  exit 0
else
  echo "=========================================================="
  echo "❌ SMOKE CHECKS FAILED! Initiating Rollback job..."
  echo "=========================================================="
  
  # Rollback trigger: Re-map container tags back to the previous stable release ('latest')
  if docker image inspect ecommerce-api:latest >/dev/null 2>&1; then
    echo "🔄 Rolling back active containers to the last stable 'latest' tag..."
    API_IMAGE_TAG=latest FRONTEND_IMAGE_TAG=latest DB_HOST=postgres docker compose up -d api frontend
    echo "✅ Rollback complete. System successfully restored to last stable state."
  else
    echo "⚠️ Rollback failed: No stable 'latest' tag exists in container registry."
  fi
  
  exit 1
fi
