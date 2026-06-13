# PriceIQ Backend — Demo Commands

## Prerequisites

```bash
# 1. Copy env and fill in your credentials
cp .env.example .env
# Edit .env with your Supabase URL, keys, JWT secret, etc.

# 2. Place your Firebase service account JSON
# Download from: Firebase Console → Project Settings → Service Accounts → Generate New Private Key
# Save as: backend/serviceAccountKey.json

# 3. Run the SQL migration in Supabase
# Go to: Supabase Dashboard → SQL Editor → New Query
# Paste contents of: db/migrations/001_initial_schema.sql → Run

# 4. Install Python deps for ML service
cd ml_service && pip install -r requirements.txt && cd ..

# 5. Start ML service (in a separate terminal)
cd ml_service && uvicorn app:app --host 0.0.0.0 --port 5002

# 6. Start Go backend (in another terminal)
go run main.go
```

---

## Demo Commands (run these with the server on http://localhost:8080)

### 1. Health Check
```bash
curl http://localhost:8080/health | jq
```

### 2. Sign Up
```bash
curl -X POST http://localhost:8080/api/auth/signup \
  -H "Content-Type: application/json" \
  -d '{
    "email": "demo@priceiq.app",
    "password": "demo123456",
    "name": "Demo User"
  }' | jq
```
Save the `access_token` from the response:
```bash
TOKEN="paste-your-access-token-here"
```

### 3. Login (if already signed up)
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "demo@priceiq.app",
    "password": "demo123456"
  }' | jq

TOKEN="paste-your-access-token-here"
```

### 4. Get Profile
```bash
curl http://localhost:8080/api/auth/me \
  -H "Authorization: Bearer $TOKEN" | jq
```

### 5. Track a Product (paste an Amazon URL)
```bash
curl -X POST http://localhost:8080/api/products/track \
  -H "Authorization: Bearer """ \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://www.amazon.in/Sony-WH-CH720N-Cancellation-Bluetooth-Headphones/dp/B0F5PXSSG6/?_encoding=UTF8&pd_rd_w=k1eL9&content-id=amzn1.sym.e1111eab-23fc-4988-aab5-fa55f0b13433&pf_rd_p=e1111eab-23fc-4988-aab5-fa55f0b13433&pf_rd_r=01095XHG34XWBES9XNK3&pd_rd_wg=TglYR&pd_rd_r=5db28f64-79cd-446d-a50e-a775a8371299&ref_=pd_hp_d_btf_ls_gwc_pc_en2_"
  }' | jq
```
Save the `product_id` and `listing_id` from the response:
```bash
PRODUCT_ID="paste-product-id"
LISTING_ID="paste-listing-id"
```

### 6. Get Product Details
```bash
curl http://localhost:8080/api/products/$PRODUCT_ID | jq
```

### 7. Get Listings for a Product
```bash
curl http://localhost:8080/api/products/$PRODUCT_ID/listings | jq
```

### 8. Compare Prices
```bash
curl http://localhost:8080/api/compare/$PRODUCT_ID | jq
```

### 9. Compare by URL (paste URL, auto-scrape)
```bash
curl -X POST http://localhost:8080/api/compare/url \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://www.flipkart.com/apple-iphone-15/p/itm1234567890"
  }' | jq
```

### 10. Price History
```bash
curl "http://localhost:8080/api/prices/$LISTING_ID/history?range=30d" | jq
```

### 11. Price Predictions
```bash
curl http://localhost:8080/api/prices/$LISTING_ID/predict | jq
```

### 12. Search Products
```bash
curl "http://localhost:8080/api/products/search?q=iphone&page=1" | jq
```

### 13. Trending Products
```bash
curl "http://localhost:8080/api/products/trending?limit=5" | jq
```

### 14. My Tracked Products
```bash
curl http://localhost:8080/api/products/me \
  -H "Authorization: Bearer $TOKEN" | jq
```

### 15. Create Price Alert
```bash
curl -X POST http://localhost:8080/api/alerts \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "{
    \"product_id\": \"$PRODUCT_ID\",
    \"target_price\": 15000,
    \"notify_email\": true,
    \"notify_push\": true
  }" | jq
```
Save the `alert_id`:
```bash
ALERT_ID="paste-alert-id"
```

### 16. List My Alerts
```bash
curl http://localhost:8080/api/alerts \
  -H "Authorization: Bearer $TOKEN" | jq
```

### 17. Update Alert
```bash
curl -X PUT http://localhost:8080/api/alerts/$ALERT_ID \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"target_price": 12000}' | jq
```

### 18. Delete Alert
```bash
curl -X DELETE http://localhost:8080/api/alerts/$ALERT_ID \
  -H "Authorization: Bearer $TOKEN" | jq
```

### 19. Get Reviews for a Listing
```bash
curl "http://localhost:8080/api/reviews/$LISTING_ID" | jq
```

### 20. Review Analysis (fake review stats)
```bash
curl "http://localhost:8080/api/reviews/$LISTING_ID/analysis" | jq
```

### 21. Admin — System Stats
```bash
curl http://localhost:8080/api/admin/stats \
  -H "Authorization: Bearer $TOKEN" | jq
```

### 22. Admin — Force Scrape a Product
```bash
curl -X POST http://localhost:8080/api/admin/scrape/$PRODUCT_ID \
  -H "Authorization: Bearer $TOKEN" | jq
```

### 23. Admin — Force Scrape All Products
```bash
curl -X POST http://localhost:8080/api/admin/scrape/all \
  -H "Authorization: Bearer $TOKEN" | jq
```

### 24. Admin — Classify Reviews with BERT
```bash
curl -X POST http://localhost:8080/api/admin/reviews/$LISTING_ID/classify \
  -H "Authorization: Bearer $TOKEN" | jq
```

### 25. Untrack a Product
```bash
curl -X DELETE http://localhost:8080/api/products/me/$PRODUCT_ID \
  -H "Authorization: Bearer $TOKEN" | jq
```

### 26. Update Profile (set FCM token)
```bash
curl -X PUT http://localhost:8080/api/auth/me \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "Updated Name", "fcm_token": "your-device-fcm-token"}' | jq
```

### 27. Refresh Token
```bash
curl -X POST http://localhost:8080/api/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "your-refresh-token"}' | jq
```

### 28. Logout
```bash
curl -X POST http://localhost:8080/api/auth/logout \
  -H "Authorization: Bearer $TOKEN" | jq
```

---

## ML Service Direct Test (port 5002)

### Health
```bash
curl http://localhost:5002/health | jq
```

### Classify Reviews (BERT + heuristics)
```bash
curl -X POST http://localhost:5002/classify-reviews \
  -H "Content-Type: application/json" \
  -d '{
    "reviews": [
      {"id": "1", "text": "Amazing product! Best purchase ever. Highly recommend to everyone!", "rating": 5.0, "verified_purchase": true, "helpful_votes": 12},
      {"id": "2", "text": "Good", "rating": 5.0, "verified_purchase": false, "helpful_votes": 0},
      {"id": "3", "text": "Terrible quality, broke within a week. Complete waste of money. Do not buy this garbage.", "rating": 5.0, "verified_purchase": false, "helpful_votes": 0},
      {"id": "4", "text": "Decent product for the price. Build quality could be better but works as expected. Battery life is around 6 hours with normal usage.", "rating": 3.0, "verified_purchase": true, "helpful_votes": 5}
    ]
  }' | jq
```
Expected: review 2 and 3 should flag as fake (short + unverified, and sentiment-rating mismatch).

### Predict Prices
```bash
curl -X POST http://localhost:5002/predict-price \
  -H "Content-Type: application/json" \
  -d '{
    "listing_id": "test-123",
    "history": [
      {"date": "2026-03-01", "price": 25000},
      {"date": "2026-03-05", "price": 24500},
      {"date": "2026-03-10", "price": 24000},
      {"date": "2026-03-15", "price": 23800},
      {"date": "2026-03-20", "price": 24200},
      {"date": "2026-03-25", "price": 23500},
      {"date": "2026-03-30", "price": 23000},
      {"date": "2026-04-05", "price": 22800}
    ]
  }' | jq
```

### Match Products
```bash
curl -X POST http://localhost:5002/match-products \
  -H "Content-Type: application/json" \
  -d '{
    "product_name": "Apple iPhone 15 128GB Blue",
    "candidates": [
      "APPLE iPhone 15 (Blue, 128 GB)",
      "Samsung Galaxy S24 128GB",
      "iPhone 15 Blue 128GB - Apple",
      "OnePlus 12 256GB"
    ]
  }' | jq
```
Expected: candidates 0 and 2 should match with high similarity.



curl -X POST http://localhost:8080/api/products/track \
  -H "Authorization:eyJhbGciOiJFUzI1NiIsImtpZCI6Ijk3MGY4NjE5LTg2OTktNGYyNS05NzViLTdhMWY2ZTU3ZDA0MyIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJodHRwczovL2J3aGlpbXJ0bnNmYXV2dnNhdHBtLnN1cGFiYXNlLmNvL2F1dGgvdjEiLCJzdWIiOiIxYjU1NDJmYi1mMDU5LTQyNTEtODBkOC02ZGZmZGNkOWFjYjEiLCJhdWQiOiJhdXRoZW50aWNhdGVkIiwiZXhwIjoxNzc1ODAyMjQyLCJpYXQiOjE3NzU3OTg2NDIsImVtYWlsIjoiZHVtbXlAcHJpY2VpcS5hcHAiLCJwaG9uZSI6IiIsImFwcF9tZXRhZGF0YSI6eyJwcm92aWRlciI6ImVtYWlsIiwicHJvdmlkZXJzIjpbImVtYWlsIl19LCJ1c2VyX21ldGFkYXRhIjp7ImVtYWlsIjoiZHVtbXlAcHJpY2VpcS5hcHAiLCJlbWFpbF92ZXJpZmllZCI6dHJ1ZSwibmFtZSI6IkRlbW8gVXNlciIsInBob25lX3ZlcmlmaWVkIjpmYWxzZSwic3ViIjoiMWI1NTQyZmItZjA1OS00MjUxLTgwZDgtNmRmZmRjZDlhY2IxIn0sInJvbGUiOiJhdXRoZW50aWNhdGVkIiwiYWFsIjoiYWFsMSIsImFtciI6W3sibWV0aG9kIjoicGFzc3dvcmQiLCJ0aW1lc3RhbXAiOjE3NzU3OTg2NDJ9XSwic2Vzc2lvbl9pZCI6IjdiNTU5NzA0LWFkYWItNGFlOC1hNGU4LWE3MTQwZGYwMWU4ZCIsImlzX2Fub255bW91cyI6ZmFsc2V9.aNoYT2Cwm9jCZwCg7DJQn-2Rm3qhGxe1ZuegSZNGoBayq7wy_E8TBRpvLi3qcDNPQKF8L2Y98x8e9jWGKxbLSw" \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://www.amazon.in/Sony-WH-CH720N-Cancellation-Bluetooth-Headphones/dp/B0F5PXSSG6/"
  }' | jq
