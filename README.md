# Flight Aggregator (MMT-style)

Backend that aggregates flight results from multiple airlines **concurrently** and returns combined results—like a MakeMyTrip search panel for a given day.

## Design

- **Concurrent**: All 5 airline providers are called in parallel via `golang.org/x/sync/errgroup`.
- **Context-aware**: Request timeout (default 8s) and cancellation so slow airlines don’t block the response.
- **Provider interface**: Each airline implements `Provider`; easy to add real HTTP clients later.
- **Thread-safe**: Results are merged with a mutex; no data races.

## Run

```bash
cd ~/Desktop/flight-aggregator
go mod tidy
go run .
```

## API

**Search flights (GET)**

```
GET /api/flights/search?origin=DEL&destination=BOM&date=2025-02-10
```

- `origin` – IATA code (e.g. DEL)
- `destination` – IATA code (e.g. BOM)
- `date` – YYYY-MM-DD

Response includes `flights`, `total`, `search_in_ms` (time taken), and `sources` (airlines that responded).

**Health**

```
GET /health
```

## Project layout

```
flight-aggregator/
├── main.go              # Entry, wires providers + HTTP
├── models/flight.go     # Flight, SearchRequest, SearchResponse
├── providers/           # Airline “clients” (mock for now)
│   ├── provider.go      # Interface
│   ├── mock_*.go        # IndiGo, Air India, SpiceJet, Vistara, Akasa
├── service/aggregator.go  # Concurrent search + merge
└── handlers/search.go   # HTTP handler
```

## Replacing mocks with real APIs

Implement `providers.Provider` for each airline and call their HTTP APIs inside `Search(ctx, req)`. Use the same `ctx` for the HTTP request so timeouts and cancellation still work. No changes needed in the aggregator or handler.
