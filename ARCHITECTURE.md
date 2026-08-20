# Architecture

## System Overview

```
┌─────────────────────────────────────────────────────┐
│                    Frontend                          │
│              SvelteKit + TypeScript                  │
│              Tailwind CSS + ECharts                 │
│              MapLibre GL JS                         │
└───────────────────────┬─────────────────────────────┘
                        │ REST API
┌───────────────────────┴─────────────────────────────┐
│                    Backend                           │
│                    Go (Chi)                          │
│  ┌─────────────┬──────────────┬──────────────────┐  │
│  │ Handlers    │ Simulation   │ AI Integration   │  │
│  │ (HTTP)      │ Engine       │ (OpenAI)         │  │
│  ├─────────────┼──────────────┼──────────────────┤  │
│  │ Auth        │ Financial    │ Risk Analysis    │  │
│  │ Business    │ Calculations │ Forecasting      │  │
│  │ Scenarios   │ Deterministic│ Location Intel   │  │
│  └─────────────┴──────────────┴──────────────────┘  │
└───────────────────────┬─────────────────────────────┘
                        │
┌───────────────────────┴─────────────────────────────┐
│                 PostgreSQL Database                   │
│  users | businesses | products | expenses |          │
│  employees | scenarios | scenario_results |          │
│  forecasts | risk_alerts | reports | ...             │
└─────────────────────────────────────────────────────┘
```

## Data Flow

1. **User Input** → SvelteKit form/submission
2. **API Request** → Go Chi router → Handler
3. **Business State** → Loaded from PostgreSQL
4. **Scenario Parameters** → Parsed from user input
5. **Deterministic Simulation** → Go engine calculates results
6. **Risk Analysis** → Rule-based risk detection
7. **AI Interpretation** → OpenAI explains results (optional)
8. **Response** → JSON to frontend
9. **Visualization** → ECharts renders charts

## Key Design Decisions

### Why Deterministic Simulation?

The simulation engine uses fixed mathematical formulas. This means:
- Results are reproducible
- Users can verify calculations
- No random "AI predictions" for financial data
- AI only explains results, never generates them

### Why Go for Backend?

- Strong type safety
- Excellent performance
- Good concurrency model
- Explicit SQL/database architecture
- Clear separation of concerns

### Why SvelteKit for Frontend?

- Small bundle size
- No virtual DOM overhead
- TypeScript support
- Server-side rendering capability
- Modern web standards

## Security

- JWT authentication with bcrypt password hashing
- Server-side API key storage
- CORS configuration
- Input validation on all endpoints
- SQL injection prevention (parameterized queries)
- Rate limiting ready
