#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

base_url=${BASE_URL:-http://127.0.0.1:8080/api/v1}
run_id="$(date +%s)-$$"
run_bruno() {
  bru run "$@" --env Local --env-var "baseUrl=$base_url" --bail
}

run_bruno --env-var "email=checkout-$run_id@example.com" --exclude-tags manual

# Checkout consumes the cart item, so test removal with a separate account.
run_bruno Authentication/Register.bru 'Cart and orders/Add to cart.bru' \
  'Cart and orders/Remove cart item.bru' 'Session/Change password.bru' \
  --env-var "email=removal-$run_id@example.com" --env-var newPassword=changed-demo-456
