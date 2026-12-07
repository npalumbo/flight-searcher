//go:build integration

package nuitee_test

import (
	"context"
	"os"
	"testing"
	"time"

	"flight-searcher/nuitee"
)

func sandboxClient(t *testing.T) *nuitee.Client {
	t.Helper()
	key := os.Getenv("NUITEE_API_KEY")
	if key == "" {
		key = os.Getenv("SANDBOX_API_KEY")
	}
	if key == "" {
		t.Skip("NUITEE_API_KEY or SANDBOX_API_KEY not set")
	}
	c, err := nuitee.NewClient(key)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}

func TestSandboxFlightSearchFlow(t *testing.T) {
	c := sandboxClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	airports, err := c.SearchAirports(ctx, "JFK")
	if err != nil {
		t.Fatalf("SearchAirports: %v", err)
	}
	if len(airports.Data) == 0 || len(airports.Data[0].Airports) == 0 {
		t.Fatalf("expected airport results for JFK, got %+v", airports)
	}

	searchDate := time.Now().AddDate(0, 3, 0).Format("2006-01-02")
	rates, err := c.SearchRates(ctx, &nuitee.SearchRatesRequest{
		Legs: []nuitee.SearchLeg{
			{Origin: "JFK", Destination: "LHR", Date: searchDate, Direction: nuitee.DirectionOutbound},
		},
		Adults:   1,
		Currency: "USD",
		Country:  "US",
	})
	if err != nil {
		t.Fatalf("SearchRates: %v", err)
	}
	if len(rates.Data) == 0 || len(rates.Data[0].Journeys) == 0 {
		t.Log("sandbox returned 0 journeys for route/date")
		return
	}

	firstOfferID := rates.Data[0].Journeys[0].Offers[0].OfferID
	if firstOfferID == "" {
		t.Fatal("expected non-empty offerId")
	}

	verified, err := c.VerifyOffer(ctx, &nuitee.VerifyOfferRequest{OfferID: firstOfferID})
	if err != nil {
		t.Fatalf("VerifyOffer: %v", err)
	}
	if len(verified.Data) == 0 {
		t.Fatal("expected verify data")
	}

	stream, err := c.StreamRates(ctx, &nuitee.SearchRatesRequest{
		Legs: []nuitee.SearchLeg{
			{Origin: "JFK", Destination: "LHR", Date: searchDate, Direction: nuitee.DirectionOutbound},
		},
		Adults:   1,
		Currency: "USD",
		Country:  "US",
	})
	if err != nil {
		t.Fatalf("StreamRates: %v", err)
	}
	defer stream.Close()

	eventCount := 0
	for stream.Next() {
		eventCount++
	}
	if err := stream.Err(); err != nil {
		t.Fatalf("StreamRates err: %v", err)
	}
	if eventCount == 0 {
		t.Fatal("expected at least 1 SSE event")
	}
}
