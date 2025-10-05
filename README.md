# Fullstack Go URL Manager

A fullstack web application built entirely with Go for saving and managing URLs with notes.

## Tech Stack

- **Backend**: Go with chi router
- **Frontend**: Templ (type-safe Go templates) + Alpine.js
- **Database**: PostgreSQL
- **Styling**: Tailwind CSS
- **Deployment**: Docker Compose

## Features

- Save URLs with notes
- View all saved URLs
- Delete URLs
- Responsive UI with Tailwind CSS
- Client-side interactivity with Alpine.js

## Prerequisites

- Go 1.21+
- Node.js 18+
- Docker and Docker Compose
- Templ CLI: `go install github.com/a-h/templ/cmd/templ@latest`

## Quick Start

1. **Start the database**:
   ```bash
   make db-up
   ```

2. **Build and run the application**:
   ```bash
   make run
   ```

3. **Open your browser**:
   Navigate to http://localhost:8080

## Development

The project includes a Makefile with helpful commands:

- `make build` - Build the application
- `make run` - Build and run the application
- `make db-up` - Start PostgreSQL database
- `make db-down` - Stop the database
- `make clean` - Clean generated files

## Manual Setup

1. Install dependencies:
   ```bash
   go mod download
   npm install
   ```

2. Start the database:
   ```bash
   docker-compose up -d
   ```

3. Generate Templ templates:
   ```bash
   templ generate
   ```

4. Build Tailwind CSS:
   ```bash
   npm run build:css
   ```

5. Run the application:
   ```bash
   go run cmd/app/main.go
   ```

## Project Structure

```
.
├── cmd/app/              # Application entry point
├── internal/
│   ├── database/         # Database connection and queries
│   ├── handlers/         # HTTP handlers
│   └── models/           # Data models
├── templates/            # Templ template files
├── static/css/           # CSS files
├── migrations/           # Database migrations
├── docker-compose.yml    # Docker Compose configuration
└── Makefile             # Build automation
```

## Environment Variables

Create a `.env` file in the root directory:

```env
DATABASE_URL=postgres://urlmanager:urlmanager123@localhost:5432/urlmanager?sslmode=disable
PORT=8080
```

## License

MIT
