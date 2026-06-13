# PriceIQ Backend - Progress Tracker

## Status: Backend Complete (Go + Python ML + BERT) | Build: PASSING

---

## Completed

### Phase 1-3: Foundation
- [x] Project scaffold (`go mod init`, directory structure)
- [x] Config loader (`config/config.go`, `.env.example`)
- [x] Supabase DB client (`db/supabase.go`)
- [x] Migration SQL (`db/migrations/001_initial_schema.sql`) — 8 tables, indexes, RLS, triggers
- [x] Utils (response helpers, logger, validator, URL parser)
- [x] All models (user, product, price, review, alert)

### Phase 4-5: Middleware + Auth
- [x] JWT auth middleware (Supabase token validation)
- [x] CORS, rate limiting, request logger middleware
- [x] Auth handler — signup, login, refresh, logout, get/update profile
- [x] Auth service — proxies to Supabase GoTrue API

### Phase 6-7: Products + Scrapers
- [x] Product service — CRUD, search (full-text), track/untrack, trending
- [x] Product handler — all 7 endpoints
- [x] URL parser — detects platform from URL, extracts product ID
- [x] Scraper interface + registry
- [x] HTTP client with UA rotation, proxy support, random delays
- [x] Amazon scraper (goquery HTML parsing, ASIN extraction)
- [x] Flipkart scraper (LD+JSON + HTML fallback)
- [x] Snapdeal scraper (HTML parsing)
- [x] Myntra scraper (embedded JSON extraction)
- [x] Meesho scraper (__NEXT_DATA__ + regex fallback)
- [x] Product name matcher (Jaccard similarity)

### Phase 8-9: Comparison + Price History + Alerts
- [x] Comparison service + handler (side-by-side with best deal badge)
- [x] Price service + handler (history with 7d/30d/90d/180d/1y ranges, predictions)
- [x] Alert service + handler (CRUD, trigger logic)
- [x] Notification service (Resend email + FCM push)

### Phase 10: Cron Scheduler
- [x] Scheduler (`robfig/cron`) with daily scrape, alert check, weekly review classify
- [x] Jobs: DailyScrape, CheckAlerts, ClassifyReviews

### Phase 11: ML Service (Python + BERT)
- [x] FastAPI app with 3 endpoints + health check + model preloading
- [x] Review classifier — **hybrid BERT + heuristics**:
  - Layer 1: `nlptown/bert-base-multilingual-uncased-sentiment` (5-class star prediction)
  - Layer 2: 9 rule-based heuristic signals
  - Combination: 0.45 BERT + 0.55 heuristic weighted score
  - Key signal: sentiment-rating mismatch (5-star review with negative text = fake)
  - Graceful fallback to heuristics-only if BERT fails
- [x] Price predictor (linear regression + moving average, 30-day forecast)
- [x] Product matcher (Jaro-Winkler + Jaccard blend)

### Phase 12: Admin + Affiliate + Wiring
- [x] Admin handler — stats, **real force scrape** (concurrent per-listing), scrape-all (background)
- [x] Affiliate service (Amazon Associates, Flipkart affiliate URL generation)
- [x] Review handler + classification trigger endpoint
- [x] **POST /api/compare/url** — paste URL, scrape, create product, return comparison
- [x] `main.go` — full wiring of all services, routes, scheduler
- [x] ML client in Go (HTTP calls to Python sidecar)

---

## API Endpoints (28 total)

| Group | Endpoints | Status |
|-------|-----------|--------|
| Auth | 7 (signup, login, refresh, logout, google, get me, update me) | Done |
| Products | 7 (track, get, listings, search, trending, my products, untrack) | Done |
| Comparison | 2 (compare by product_id, compare by URL) | Done |
| Price History | 2 (history with range, predictions) | Done |
| Alerts | 4 (create, list, update, delete) | Done |
| Reviews | 3 (get reviews, analysis, classify) | Done |
| Admin | 3 (stats, force scrape, scrape all) | Done |

---

## To Run

### Go Backend
```bash
cd backend
cp .env.example .env  # Fill in your Supabase credentials
go run main.go
```

### Python ML Service
```bash
cd backend/ml_service
pip install -r requirements.txt
uvicorn app:app --host 0.0.0.0 --port 5002
```

---

## Manual Steps Required

1. **Create Supabase project** → get URL, anon key, service role key, JWT secret
2. **Run SQL migration** → paste `db/migrations/001_initial_schema.sql` in Supabase SQL Editor
3. **Resend account** → API key for email alerts
4. **Firebase project** → FCM server key for push notifications
5. **Python 3.10+** → `pip install -r ml_service/requirements.txt`
6. (Optional) Amazon Associates + Flipkart Affiliate accounts

---

## Next Steps (Future)
- [ ] Google OAuth login flow
- [ ] Auto cross-platform product matching (search + scrape)
- [ ] Redis caching layer
- [ ] Upgrade price predictor to Prophet (when 90+ days of data)
- [ ] Fine-tune BERT on Indian e-commerce review dataset
- [ ] WhatsApp notifications (Business API)
- [ ] WebSocket for real-time price updates
- [ ] Browser extension API support
- [ ] Unit + integration tests
