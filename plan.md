# URL Manager - Implementation Plan

## Project Overview
A fullstack URL manager application built with Go, Templ, Alpine.js, and PostgreSQL.

## Tech Stack
- **Backend**: Go with Chi router
- **Templating**: Templ (type-safe Go templates)
- **Frontend**: Alpine.js for interactivity
- **Styling**: Tailwind CSS
- **Database**: PostgreSQL
- **Containerization**: Docker Compose

## Current Architecture

### Database Layer (`internal/database/`)
- Connection pool management with pgx/v5
- CRUD operations for URLs
- Current methods:
  - ✅ GetAllURLs
  - ✅ CreateURL
  - ✅ DeleteURL
  - ❌ GetURLByID (missing)
  - ❌ UpdateURL (missing)

### Models (`internal/models/`)
- URL model with ID, URL, Notes, CreatedAt, UpdatedAt

### Handlers (`internal/handlers/`)
- HTTP request handlers
- Current handlers:
  - ✅ HandleIndex (displays all URLs)
  - ✅ HandleCreateURL
  - ✅ HandleDeleteURL
  - ❌ HandleGetURL (missing)
  - ❌ HandleUpdateURL (missing)

### Templates (`templates/`)
- Templ components for rendering HTML
- Layout and Index templates

### Routes
- GET `/` - Index page with all URLs
- POST `/urls` - Create new URL
- POST `/urls/{id}/delete` - Delete URL
- Static files served from `/static/*`

## Implementation Steps

### Phase 1: Complete Backend CRUD Operations
1. Add `GetURLByID(ctx, id)` method to database layer
2. Add `UpdateURL(ctx, id, url, notes)` method to database layer
3. Add `HandleGetURL` handler for fetching single URL
4. Add `HandleUpdateURL` handler for updating URLs
5. Add routes:
   - GET `/urls/{id}` - Get single URL
   - POST `/urls/{id}/update` - Update URL

### Phase 2: Build & Run
1. Generate templ files with `templ generate`
2. Build CSS with `npm run build:css`
3. Run the application with `go run cmd/app/main.go`

### Phase 3: Testing
Test all CRUD operations:
1. **Create**: Submit new URL via form
2. **Read (All)**: View list of all URLs on index page
3. **Read (Single)**: Fetch single URL by ID
4. **Update**: Modify existing URL
5. **Delete**: Remove URL from database

## Database Schema
```sql
CREATE TABLE urls (
    id SERIAL PRIMARY KEY,
    url TEXT NOT NULL,
    notes TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

## Environment Variables
- `DATABASE_URL`: PostgreSQL connection string
- `PORT`: Application port (default: 8080)

## Development Commands
- `make dev`: Start development mode with hot reload
- `make build`: Build application
- `make run`: Build and run application
- `make db-up`: Start database container
- `make db-down`: Stop database container
