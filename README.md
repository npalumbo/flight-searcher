# Nuitee Flight Search Go Integration

Go client and CLI for the Nuitee Connect (LiteAPI v3.0) Flight Search APIs (`https://api.liteapi.travel/v3.0`). 
It includes a Web UI in the fashion of Google flights. Disclaimer: 100% of this code was produced by AI.

## Covered Endpoints

- **Flight Rates Search**: `POST /flights/rates` (`Client.SearchRates`)
- **Streaming Flight Rates (SSE)**: `POST /flights/rates` with `Accept: text/event-stream` (`Client.StreamRates`)
- **Verify Flight Offer**: `POST /flights/verify` (`Client.VerifyOffer`)
- **Flexible-Date Price Matrix**: `POST /flights/rates/matrix` (`Client.SearchMatrix`, `Client.StreamMatrix`)
- **Airline Booking Links**: `POST /flights/booking-links` (`Client.GetBookingLinks`)
- **Airports & Airlines Lookup**:
  - `GET /data/flights/airports/` (`Client.SearchAirports`)
  - `GET /data/flights/airports/iatas` (`Client.ListAirportIATAs`)
  - `GET /data/flights/airports/iatas/{iataCode}` (`Client.GetAirportByIATA`)
  - `GET /data/flights/airlines/` (`Client.ListAirlines`)
  - `GET /data/flights/airlines/iatas/` (`Client.ListAirlineIATAs`)
  - `GET /data/flights/airlines/iatas/{iataCode}` (`Client.GetAirlineByIATA`)

## Usage

```go
client, err := nuitee.NewClient(os.Getenv("NUITEE_API_KEY"))
if err != nil {
	log.Fatal(err)
}

resp, err := client.SearchRates(ctx, &nuitee.SearchRatesRequest{
	Legs: []nuitee.SearchLeg{
		{Origin: "JFK", Destination: "LHR", Date: "2027-03-15", Direction: nuitee.DirectionOutbound},
	},
	Adults:   1,
	Currency: "USD",
	Country:  "US",
})
```

### Streaming Search (SSE)

```go
stream, err := client.StreamRates(ctx, req)
if err != nil {
	log.Fatal(err)
}
defer stream.Close()

for stream.Next() {
	ev := stream.Event()
	// ev.Event is "rates-chunk", "rates-complete", etc.
	_ = ev.Data
}
if err := stream.Err(); err != nil {
	log.Fatal(err)
}
```

## Running Tests & CLI

Unit tests (offline, `httptest`):

```bash
go test ./...
```

Live sandbox integration tests (requires `SANDBOX_API_KEY` or `NUITEE_API_KEY`):

```bash
source .envrc && go test -tags=integration -v ./...
```

Example web UI (Google Flights-style search & results):

```bash
source .envrc
go run ./cmd/server -addr=:8080
# Open http://localhost:8080
```

Example CLI:

```bash
source .envrc
go run ./cmd/flight-search -mode=rates -origin=JFK -destination=LHR -date=2027-03-15
go run ./cmd/flight-search -mode=stream -origin=JFK -destination=LHR -date=2027-03-15
go run ./cmd/flight-search -mode=airports -q=JFK
```
