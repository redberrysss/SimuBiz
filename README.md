# SimuBiz AI

**"Know what happens before you make the decision."**

AI-powered business simulation platform for small and medium-sized businesses. Simulate pricing, hiring, expansion, costs and market changes before they happen.

## Architecture

```
User Input → Business Model → Scenario → Deterministic Simulation → Results → Risk Analysis → AI Explanation
```

### Core Principle

The simulation engine calculates all financial numbers. AI interprets and explains the calculated results. AI never invents financial data.

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Frontend | SvelteKit + TypeScript + Tailwind CSS |
| Backend | Go (Chi router) |
| Database | PostgreSQL |
| AI | OpenAI API (server-side) |
| Charts | Apache ECharts |
| Maps | MapLibre GL JS |
| Auth | JWT (bcrypt + HMAC) |
| Deploy | Docker Compose |

## Quick Start

### Prerequisites

- Docker & Docker Compose
- Node.js 20+
- Go 1.24+

### Running with Docker

```bash
cp .env.example .env
docker-compose up -d
```

Frontend: http://localhost:5173
API: http://localhost:8080

### Running Locally

**Database:**
```bash
docker run -d --name simubiz-db \
  -e POSTGRES_USER=simubiz \
  -e POSTGRES_PASSWORD=simubiz_secret \
  -e POSTGRES_DB=simubiz \
  -p 5432:5432 postgres:16-alpine
```

**Backend:**
```bash
cd apps/api
go mod tidy
go run ./cmd/server/main.go
```

**Frontend:**
```bash
cd apps/web
npm install
npm run dev
```

## Project Structure

```
simubiz/
├── apps/
│   ├── web/                    # SvelteKit frontend
│   │   └── src/
│   │       ├── routes/         # SvelteKit routes
│   │       ├── app.css         # Design system
│   │       └── app.html        # HTML template
│   │
│   └── api/                    # Go backend
│       ├── cmd/server/         # Entry point
│       └── internal/
│           ├── simulation/     # Financial engine
│           ├── handlers/       # HTTP handlers
│           ├── middleware/      # Auth, CORS, etc.
│           ├── database/       # DB connection
│           ├── config/         # Configuration
│           ├── business/       # Business logic
│           ├── risk/           # Risk analysis
│           ├── forecast/       # Forecasting
│           ├── ai/             # AI integration
│           └── location/       # Geospatial
│
├── database/
│   ├── migrations/             # SQL schema
│   └── seeds/                  # Demo data
│
├── docker-compose.yml
└── .env.example
```

## Simulation Engine

The Go simulation engine (`internal/simulation/`) is independent from HTTP handlers and fully testable.

### Supported Scenarios

- Price changes (with demand elasticity)
- Sales volume changes
- Employee additions/salary changes
- Rent changes
- Supplier cost changes
- Custom scenarios

### Financial Metrics Calculated

- Revenue, COGS, Gross Profit
- Operating Expenses, Net Profit
- Gross Margin, Net Margin
- Break-even analysis
- Risk detection

## Running Tests

**Simulation engine:**
```bash
cd apps/api
go test ./internal/simulation/ -v
```

**Frontend type check:**
```bash
cd apps/web
npx svelte-check
```

## Demo

Try the demo business "Kopi Kita" - a Malaysian coffee shop with realistic data. No account required.

## Environment Variables

See `.env.example` for all configuration options.

Key variables:
- `DATABASE_URL` - PostgreSQL connection string
- `JWT_SECRET` - Authentication secret
- `OPENAI_API_KEY` - OpenAI API key (optional)

## License

Private - All rights reserved.
