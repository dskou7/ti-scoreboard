# TI Scoreboard

[![Go](https://img.shields.io/badge/Go-1.21-00ADD8?logo=go)](https://golang.org)
[![Next.js](https://img.shields.io/badge/Next.js-14-000000?logo=next.js)](https://nextjs.org)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-336791?logo=postgresql)](https://www.postgresql.org)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Board game score tracking application with Go backend and Next.js frontend.

## Quick Start (with Docker)

```bash
docker-compose up -d
```

This will start:
- PostgreSQL database on port 5432
- Go backend on port 8080
- Database schema is auto-initialized

## Quick Start (manual)

### Prerequisites
- Go 1.21+ 
- Node.js 18+
- PostgreSQL 14+

### 1. Start PostgreSQL
```bash
# Using Docker
docker run --name ti-scoreboard-postgres -e POSTGRES_USER=postgres -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=ti_scoreboard -p 5432:5432 -d postgres:15-alpine

# Or use your local PostgreSQL
psql -U postgres -c "CREATE DATABASE ti_scoreboard"
psql -U postgres -d ti_scoreboard -f database/schema.sql
```

### 2. Configure Backend
Edit `backend/.env` with your database credentials:
```
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=ti_scoreboard
```

### 3. Start Backend
```bash
cd backend
go run main.go
# or
go build -o scoreboard-backend main.go
./scoreboard-backend
```

### 4. Start Frontend
```bash
npm install
npm run dev
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/players` | Get all players |
| POST | `/api/players` | Create new player (body: {name, score}) |
| PATCH | `/api/players/{id}` | Update player score (body: {delta}) |
| DELETE | `/api/players/{id}` | Delete player |
| GET | `/api/scores` | Get score history |
| POST | `/api/scores` | Record new score |

## Development

### Running Locally

```bash
# Terminal 1 - Start backend
cd backend
go run main.go

# Terminal 2 - Start frontend
npm run dev
```

### Database Setup

```bash
# Create database
psql -U postgres -c "CREATE DATABASE ti_scoreboard"

# Run schema
psql -U postgres -d ti_scoreboard -f database/schema.sql
```

## Project Structure
```
ti-scoreboard/
├── backend/
│   ├── main.go          # Go backend server
│   ├── go.mod           # Go dependencies
│   └── .env             # Database configuration
├── database/
│   └── schema.sql       # PostgreSQL schema
├── src/
│   ├── app/
│   │   ├── page.tsx     # Main page
│   │   ├── layout.tsx   # Root layout
│   │   └── globals.css  # Global styles
│   └── components/
├── package.json
├── tsconfig.json
├── next.config.js
├── docker-compose.yml
└── README.md
```

## Tech Stack

- **Frontend**: Next.js 14 (React, TypeScript, Tailwind CSS)
- **Backend**: Go 1.21, Gorilla Mux
- **Database**: PostgreSQL 15
- **Containerization**: Docker, Docker Compose

## Deployment

### Docker
```bash
docker-compose up -d
```

### Build Backend
```bash
cd backend
go build -o scoreboard-backend main.go
./scoreboard-backend
```

## License

MIT License - see [LICENSE](LICENSE) for details.