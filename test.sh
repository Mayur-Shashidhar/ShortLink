#!/bin/bash

BASE_URL="http://localhost:8080"

echo "=== Testing URL Shortener Backend ==="
echo ""

# Test 1: Create short URL
echo "1. Creating short URL for https://www.google.com..."
RESPONSE=$(curl -s -X POST $BASE_URL/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.google.com"}')

if command -v jq &> /dev/null; then
  echo "$RESPONSE" | jq .
  SHORT_CODE=$(echo "$RESPONSE" | jq -r '.short_url' | cut -d'/' -f4)
else
  echo "$RESPONSE"
  SHORT_CODE=$(echo "$RESPONSE" | grep -o 'http://localhost:8080/[^"]*' | cut -d'/' -f4)
fi

if [ -z "$SHORT_CODE" ]; then
  echo "❌ Failed to create short URL"
  exit 1
fi

echo "✅ Short code created: $SHORT_CODE"
echo ""

# Test 2: Test redirect
echo "2. Testing redirect (should return 302)..."
STATUS=$(curl -s -o /dev/null -w "%{http_code}" $BASE_URL/$SHORT_CODE)
if [ "$STATUS" = "302" ]; then
  echo "✅ Redirect working (HTTP 302)"
else
  echo "❌ Expected 302, got $STATUS"
fi
echo ""

# Test 3: Empty URL
echo "3. Testing empty URL validation..."
EMPTY_RESPONSE=$(curl -s -X POST $BASE_URL/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": ""}')
if echo "$EMPTY_RESPONSE" | grep -q "URL is required"; then
  echo "✅ Empty URL validation working"
else
  echo "❌ Empty URL validation failed"
fi
echo ""

# Test 4: Invalid URL
echo "4. Testing invalid URL validation..."
INVALID_RESPONSE=$(curl -s -X POST $BASE_URL/shorten \
  -H "Content-Type: application/json" \
  -d '{"url": "not-a-valid-url"}')
if echo "$INVALID_RESPONSE" | grep -q "Invalid URL format"; then
  echo "✅ Invalid URL validation working"
else
  echo "❌ Invalid URL validation failed"
fi
echo ""

# Test 5: Non-existent code
echo "5. Testing non-existent short code (should return 404)..."
NOT_FOUND_STATUS=$(curl -s -o /dev/null -w "%{http_code}" $BASE_URL/nonexistent123)
if [ "$NOT_FOUND_STATUS" = "404" ]; then
  echo "✅ 404 handling working"
else
  echo "❌ Expected 404, got $NOT_FOUND_STATUS"
fi
echo ""

# Test 6: Wrong method
echo "6. Testing wrong HTTP method (GET on /shorten)..."
METHOD_STATUS=$(curl -s -o /dev/null -w "%{http_code}" -X GET $BASE_URL/shorten)
if [ "$METHOD_STATUS" = "405" ]; then
  echo "✅ Method not allowed handling working"
else
  echo "❌ Expected 405, got $METHOD_STATUS"
fi
echo ""

echo "=== All Tests Complete ==="

