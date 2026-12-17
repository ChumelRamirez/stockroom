#!/usr/bin/env bash
# Adds a few sample products and orders through the public API.
# Usage: ./scripts/seed.sh [base-url]   (default http://localhost:8080)
set -euo pipefail
BASE="${1:-http://localhost:8080}"

add_product() {
  curl -fsS -X POST "$BASE/api/products" -H 'Content-Type: application/json' -d "$1" \
    | sed -E 's/.*"id":"([^"]+)".*/\1/'
}

kb=$(add_product '{"sku":"KB-001","name":"Mechanical keyboard","priceCents":8999,"stock":25}')
ms=$(add_product '{"sku":"MS-001","name":"Wireless mouse","priceCents":2999,"stock":40}')
hd=$(add_product '{"sku":"HD-001","name":"Noise-cancelling headset","priceCents":14999,"stock":6}')
add_product '{"sku":"MN-001","name":"27-inch monitor","priceCents":27999,"stock":3}' > /dev/null
add_product '{"sku":"CB-001","name":"USB-C cable","priceCents":999,"stock":120}' > /dev/null

order() {
  curl -fsS -o /dev/null -X POST "$BASE/api/orders" -H 'Content-Type: application/json' -d "$1"
}
order "{\"customerName\":\"Ada Lovelace\",\"lines\":[{\"productId\":\"$kb\",\"quantity\":1},{\"productId\":\"$ms\",\"quantity\":1}]}"
order "{\"customerName\":\"Grace Hopper\",\"lines\":[{\"productId\":\"$hd\",\"quantity\":2}]}"
order "{\"customerName\":\"Linus Torvalds\",\"lines\":[{\"productId\":\"$kb\",\"quantity\":3}]}"
echo "Seeded 5 products and 3 orders at $BASE"
