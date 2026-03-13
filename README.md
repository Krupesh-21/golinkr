# GoLinkr: Production-Grade URL Shortener

A full-stack URL shortener built with Go (backend) and React (frontend), showcasing concurrency, persistence, and web services. Live demo: [TBD]. Backend: [Render link]. Frontend: [Vercel link].

## Why This Project?
- Transitioning from React to Go: Builds on Project 1's concurrency for background jobs.
- Production thinking: Rate limiting, auto-expiry, analytics—robust without complexity.

## Tech Stack & Decisions
| Component | Choice | Why? (Pros/Cons) |
|-----------|--------|------------------|
| Router | Chi | Lightweight middleware chaining over stdlib mux (easier for rate limiting); vs. Gin (too opinionated for learning raw HTTP). |
| DB | SQLite | Zero-cost file-based persistence; teaches SQL basics without cloud setup. Vs. in-memory (loses data on restart). |
| Rate Limiter | golang.org/x/time/rate | Official, simple token-bucket rate limiter. We can wrap it in middleware easily |

## Architecture
[Embed draw.io diagram here: Simple boxes for API → DB → Expiry Goroutine → Analytics]

## Setup & Run
- Backend: `cd backend && go run cmd/server/main.go`
- Frontend: `cd frontend && npm start`

## What I Learned in Go
- [TBD: E.g., Context for graceful shutdown prevents resource leaks in servers.]

## Next: DB Schema Design

### Database
- Uses pure-Go SQLite (`modernc.org/sqlite`) for zero-dependency persistence
- Database file (`data/golinkr.db`) is **gitignore**'d — schema is applied on startup via code
- Production uses persistent volume (Render/Fly.io); local dev starts empty