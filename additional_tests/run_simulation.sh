#!/bin/bash

# Exit immediately if a command exits with a non-zero status
set -e

# Determine directory structure and move to root dir
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$ROOT_DIR"

echo "=== E-Commerce Simulation Runner ==="

# Default configuration values
VUS=10
DURATION="1m"
SLEEP_INTERVAL="1.0"
BUY_PROBABILITY="1.0"
REVIEW_PROBABILITY="1.0"
BASE_URL="https://localhost:8080/api/v1"

# Parse arguments
while [[ "$#" -gt 0 ]]; do
    case $1 in
        -v|--vus) VUS="$2"; shift ;;
        -d|--duration) DURATION="$2"; shift ;;
        -s|--sleep) SLEEP_INTERVAL="$2"; shift ;;
        -b|--buy-prob) BUY_PROBABILITY="$2"; shift ;;
        -r|--review-prob) REVIEW_PROBABILITY="$2"; shift ;;
        --base-url) BASE_URL="$2"; shift ;;
        *) echo "Unknown parameter passed: $1"; exit 1 ;;
    esac
    shift
done

# Check if .env file exists
if [ ! -f .env ]; then
    echo "Error: .env file not found at $ROOT_DIR/.env"
    exit 1
fi

# Load Stripe key from .env
STRIPE_SECRET_KEY=$(grep "^STRIPE_SECRET_KEY=" .env | cut -d'=' -f2-)
if [ -z "$STRIPE_SECRET_KEY" ]; then
    echo "Warning: STRIPE_SECRET_KEY not found in .env. Falling back to test key."
    STRIPE_SECRET_KEY="sk_test_51TmBfsFWKpq7lujWveGa5DBlUza6mgbSm1HYdMquFch5aOODGzlK71ekSYEzxDjr0UomCkXNeGsFMNPTj8DToum400PP4erS8d"
fi

# Clean up temporary .env backup if left over from a previous crashed run
if [ -f .env.bak ]; then
    echo "Found old .env.bak file. Restoring original .env first..."
    mv .env.bak .env
fi

# Backup and restore function for .env file
cleanup() {
    if [ -f .env.bak ]; then
        echo ""
        echo "=== Restoring original .env file ==="
        mv .env.bak .env
        echo "Original .env restored successfully."
        echo "Recreating backend container to restore reCAPTCHA settings..."
        docker compose up -d api
        echo "Backend container restored."
    fi
}
# Set trap to restore .env file on script completion or interruption (Ctrl+C)
trap cleanup EXIT INT TERM

echo "Backing up .env to .env.bak and temporarily disabling reCAPTCHA..."
cp .env .env.bak

# Filter out any active or commented-out RECAPTCHA_SECRET line and append a disabled setting
grep -v "RECAPTCHA_SECRET" .env > .env.tmp || true
echo 'RECAPTCHA_SECRET=""' >> .env.tmp
mv .env.tmp .env

echo "Recreating backend container to apply settings..."
docker compose up -d api

# Wait for the backend container to start up again
echo "Waiting for API to be healthy..."
sleep 3

echo ""
echo "=== Starting k6 Simulation ==="
echo "Config: VUs=$VUS, Duration=$DURATION, Sleep Interval=${SLEEP_INTERVAL}s, Buy Prob=$BUY_PROBABILITY, Review Prob=$REVIEW_PROBABILITY"
echo "Target Base URL: $BASE_URL"
echo ""

# Run k6 container with shared host network (to hit https://localhost:8080)
# We feed the script in through stdin, passing env parameters
docker run --rm -i --network=host \
  -e VUS="$VUS" \
  -e DURATION="$DURATION" \
  -e SLEEP_INTERVAL="$SLEEP_INTERVAL" \
  -e BUY_PROBABILITY="$BUY_PROBABILITY" \
  -e REVIEW_PROBABILITY="$REVIEW_PROBABILITY" \
  -e STRIPE_SECRET_KEY="$STRIPE_SECRET_KEY" \
  -e BASE_URL="$BASE_URL" \
  grafana/k6 run - < additional_tests/buy_and_review_simulation.js

echo ""
echo "Simulation completed successfully!"
