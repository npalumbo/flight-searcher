package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"flight-searcher/nuitee"
)

func main() {
	var (
		mode        = flag.String("mode", "rates", "Operation: rates, stream, matrix, airports, verify")
		origin      = flag.String("origin", "JFK", "Origin IATA code")
		destination = flag.String("destination", "LHR", "Destination IATA code")
		date        = flag.String("date", time.Now().AddDate(0, 3, 0).Format("2006-01-02"), "Outbound date (YYYY-MM-DD)")
		returnDate  = flag.String("return-date", "", "Optional return date (YYYY-MM-DD)")
		adults      = flag.Int("adults", 1, "Number of adults")
		currency    = flag.String("currency", "USD", "ISO 4217 currency code")
		country     = flag.String("country", "US", "Point-of-sale ISO country code")
		cabin       = flag.String("cabin", "", "Cabin class (ECONOMY, PREMIUM_ECONOMY, BUSINESS, FIRST)")
		maxStops    = flag.Int("max-stops", -1, "Max stops (-1 for any, 0 for non-stop)")
		flexDays    = flag.Int("flex-days", 2, "Matrix +/- flex days (1-3)")
		query       = flag.String("q", "New York", "Airport search query (for -mode=airports)")
		offerID     = flag.String("offer-id", "", "Offer ID (for -mode=verify)")
	)
	flag.Parse()

	apiKey := os.Getenv("NUITEE_API_KEY")
	if apiKey == "" {
		apiKey = os.Getenv("SANDBOX_API_KEY")
	}
	if apiKey == "" {
		log.Fatal("set NUITEE_API_KEY or SANDBOX_API_KEY in the environment")
	}

	client, err := nuitee.NewClient(apiKey)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	switch *mode {
	case "airports":
		resp, err := client.SearchAirports(ctx, *query)
		if err != nil {
			log.Fatal(err)
		}
		for _, batch := range resp.Data {
			for _, ap := range batch.Airports {
				fmt.Printf("%s  %-40s  %s, %s\n", ap.IATA, ap.Name, ap.City, ap.Country)
			}
		}

	case "verify":
		resp, err := client.VerifyOffer(ctx, &nuitee.VerifyOfferRequest{OfferID: *offerID})
		if err != nil {
			log.Fatal(err)
		}
		for _, item := range resp.Data {
			j := item.Journey
			fmt.Printf("Verified journey=%s total=%.2f %s refundable=%t changeable=%t\n",
				j.JourneyKey, j.Pricing.Display.Total, j.Pricing.Display.Currency, j.Terms.Refundable, j.Terms.Changeable)
		}

	case "matrix":
		legs := buildLegs(*origin, *destination, *date, *returnDate)
		resp, err := client.SearchMatrix(ctx, &nuitee.SearchMatrixRequest{
			Legs:     legs,
			Adults:   *adults,
			Currency: *currency,
			Country:  *country,
			FlexDays: flexDays,
		})
		if err != nil {
			log.Fatal(err)
		}
		for _, m := range resp.Data {
			if m.Cheapest != nil && m.Cheapest.Price != nil {
				fmt.Printf("Cheapest: %s -> %.2f %s\n", m.Cheapest.OutboundDate, *m.Cheapest.Price, *m.Cheapest.Currency)
			}
			for _, c := range m.Cells {
				price := "n/a"
				if c.Price != nil && c.Currency != nil {
					price = fmt.Sprintf("%.2f %s", *c.Price, *c.Currency)
				}
				ret := "-"
				if c.ReturnDate != nil {
					ret = *c.ReturnDate
				}
				fmt.Printf("  out=%s (%+d) ret=%s  %s\n", c.OutboundDate, c.OutboundOffset, ret, price)
			}
		}

	case "rates":
		req := buildRatesRequest(*origin, *destination, *date, *returnDate, *adults, *currency, *country, *cabin, *maxStops)
		resp, err := client.SearchRates(ctx, req)
		if err != nil {
			log.Fatal(err)
		}
		printRates(resp)

	case "stream":
		req := buildRatesRequest(*origin, *destination, *date, *returnDate, *adults, *currency, *country, *cabin, *maxStops)
		stream, err := client.StreamRates(ctx, req)
		if err != nil {
			log.Fatal(err)
		}
		defer stream.Close()
		for stream.Next() {
			ev := stream.Event()
			fmt.Printf("[SSE event=%s]\n", ev.Event)
			if ev.StreamError != nil {
				log.Printf("stream error event: %v", ev.StreamError)
				continue
			}
			printRates(&ev.Data)
		}
		if err := stream.Err(); err != nil {
			log.Fatal(err)
		}

	default:
		log.Fatalf("unknown mode %q (expected: rates, stream, matrix, airports, verify)", *mode)
	}
}

func buildLegs(origin, destination, date, returnDate string) []nuitee.SearchLeg {
	legs := []nuitee.SearchLeg{
		{
			Origin:      strings.ToUpper(origin),
			Destination: strings.ToUpper(destination),
			Date:        date,
			Direction:   nuitee.DirectionOutbound,
		},
	}
	if returnDate != "" {
		legs = append(legs, nuitee.SearchLeg{
			Origin:      strings.ToUpper(destination),
			Destination: strings.ToUpper(origin),
			Date:        returnDate,
			Direction:   nuitee.DirectionInbound,
		})
	}
	return legs
}

func buildRatesRequest(origin, destination, date, returnDate string, adults int, currency, country, cabin string, maxStops int) *nuitee.SearchRatesRequest {
	req := &nuitee.SearchRatesRequest{
		Legs:       buildLegs(origin, destination, date, returnDate),
		Adults:     adults,
		Currency:   currency,
		Country:    country,
		CabinClass: nuitee.CabinClass(cabin),
		Sort: &nuitee.SearchSort{
			SortBy:    nuitee.SortByPrice,
			SortOrder: nuitee.SortOrderAsc,
		},
	}
	if maxStops >= 0 {
		req.Filters = &nuitee.SearchFilters{MaxStops: &maxStops}
	}
	return req
}

func printRates(resp *nuitee.SearchRatesResponse) {
	if resp == nil {
		return
	}
	for _, batch := range resp.Data {
		fmt.Printf("Found %d journeys (searchId=%s)\n", len(batch.Journeys), batch.SearchID)
		limit := min(10, len(batch.Journeys))
		for _, j := range batch.Journeys[:limit] {
			if len(j.Offers) == 0 || len(j.Segments) == 0 {
				continue
			}
			firstSeg := j.Segments[0]
			lastSeg := j.Segments[len(j.Segments)-1]
			offer := j.Offers[0]
			fmt.Printf("  %s->%s (%d segs) %s %s..%s  %.2f %s  offerId=%s\n",
				firstSeg.OriginCode,
				lastSeg.DestinationCode,
				len(j.Segments),
				firstSeg.Carrier.MarketingCode+firstSeg.Flight.MarketingNumber,
				firstSeg.DepartureTime,
				lastSeg.ArrivalTime,
				offer.Pricing.Display.Total,
				offer.Pricing.Display.Currency,
				offer.OfferID,
			)
		}
	}
}
