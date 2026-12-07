package nuitee_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"flight-searcher/nuitee"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func newTestClient(t *testing.T, handler http.HandlerFunc) *nuitee.Client {
	t.Helper()
	httpClient := &http.Client{
		Transport: roundTripperFunc(func(r *http.Request) (*http.Response, error) {
			rec := httptest.NewRecorder()
			handler(rec, r)
			return rec.Result(), nil
		}),
	}

	client, err := nuitee.NewClient("sand_test_key",
		nuitee.WithBaseURL("https://example.invalid"),
		nuitee.WithHTTPClient(httpClient),
	)
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	return client
}

func TestNewClientValidation(t *testing.T) {
	if _, err := nuitee.NewClient("   "); err == nil {
		t.Fatal("expected error for empty API key")
	}
}

func TestSearchRates(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/flights/rates" {
			t.Errorf("expected /flights/rates, got %s", r.URL.Path)
		}
		if got := r.Header.Get("X-API-Key"); got != "sand_test_key" {
			t.Errorf("expected X-API-Key header, got %q", got)
		}
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Errorf("expected Accept application/json, got %q", got)
		}

		var body nuitee.SearchRatesRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if len(body.Legs) != 2 || body.Legs[0].Origin != "JFK" || body.Legs[1].Direction != nuitee.DirectionInbound {
			t.Fatalf("unexpected legs payload: %+v", body.Legs)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"data": [{
				"searchId": "0199a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b",
				"sessionId": "session_123",
				"journeys": [{
					"journeyKey": "a3bbe883fe3a4f6b",
					"isCheapest": true,
					"totalDuration": {"iso8601": "PT7H45M", "minutes": 465},
					"segments": [{
						"segmentKey": "d0a8a7dd",
						"originCode": "JFK",
						"destinationCode": "CDG",
						"departureTime": "2027-07-01T16:10:00",
						"arrivalTime": "2027-07-02T05:55:00",
						"direction": "OUTBOUND",
						"duration": {"iso8601": "PT7H45M", "minutes": 465},
						"flight": {"marketingNumber": "2017", "operatingNumber": "2017"},
						"carrier": {"marketingCode": "DE", "marketingName": "Condor Flugdienst"},
						"stopCount": 0
					}],
					"offers": [{
						"offerId": "offer_abc",
						"pricing": {"display": {"total": 753.87, "currency": "USD", "base": 403.63, "fees": 0, "taxes": 350.24}, "converted": false},
						"fare": {"family": "Economy", "seatsRemaining": 7},
						"terms": {"changeable": true, "refundable": false},
						"baggage": {"hasCarryOnBag": true, "hasCheckedBag": false}
					}],
					"cheapestOffer": {
						"offerId": "offer_abc",
						"pricing": {"display": {"total": 753.87, "currency": "USD", "base": 403.63, "fees": 0, "taxes": 350.24}, "converted": false},
						"fare": {"family": "Economy", "seatsRemaining": 7},
						"terms": {"changeable": true, "refundable": false},
						"baggage": {"hasCarryOnBag": true, "hasCheckedBag": false}
					}
				}],
				"sortMetadata": {
					"price": {"journeyKey": "a3bbe883fe3a4f6b", "offerId": "offer_abc", "price": 753.87, "currency": "USD"}
				}
			}]
		}`))
	})

	maxStops := 1
	resp, err := client.SearchRates(context.Background(), &nuitee.SearchRatesRequest{
		Legs: []nuitee.SearchLeg{
			{Origin: "JFK", Destination: "CDG", Date: "2027-07-01", Direction: nuitee.DirectionOutbound},
			{Origin: "CDG", Destination: "JFK", Date: "2027-08-02", Direction: nuitee.DirectionInbound},
		},
		Adults:   1,
		Currency: "USD",
		Country:  "US",
		Filters:  &nuitee.SearchFilters{MaxStops: &maxStops},
		Sort:     &nuitee.SearchSort{SortBy: nuitee.SortByPrice, SortOrder: nuitee.SortOrderAsc},
	})
	if err != nil {
		t.Fatalf("SearchRates failed: %v", err)
	}
	if len(resp.Data) != 1 || len(resp.Data[0].Journeys) != 1 {
		t.Fatalf("unexpected response data: %+v", resp)
	}
	journey := resp.Data[0].Journeys[0]
	if journey.Offers[0].OfferID != "offer_abc" || journey.Offers[0].Pricing.Display.Total != 753.87 {
		t.Fatalf("unexpected offer: %+v", journey.Offers[0])
	}
	if resp.Data[0].SortMetadata == nil || *resp.Data[0].SortMetadata.Price.OfferID != "offer_abc" {
		t.Fatalf("unexpected sort metadata: %+v", resp.Data[0].SortMetadata)
	}
}

func TestSearchRatesValidation(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called on invalid request")
	})

	cases := []struct {
		name string
		req  *nuitee.SearchRatesRequest
	}{
		{"nil request", nil},
		{"no legs", &nuitee.SearchRatesRequest{Adults: 1, Currency: "USD"}},
		{"missing origin", &nuitee.SearchRatesRequest{Legs: []nuitee.SearchLeg{{Destination: "LHR", Date: "2027-03-15"}}, Adults: 1, Currency: "USD"}},
		{"zero adults", &nuitee.SearchRatesRequest{Legs: []nuitee.SearchLeg{{Origin: "JFK", Destination: "LHR", Date: "2027-03-15"}}, Adults: 0, Currency: "USD"}},
		{"infants exceed adults", &nuitee.SearchRatesRequest{Legs: []nuitee.SearchLeg{{Origin: "JFK", Destination: "LHR", Date: "2027-03-15"}}, Adults: 1, Infants: 2, Currency: "USD"}},
		{"childrenAges mismatch", &nuitee.SearchRatesRequest{Legs: []nuitee.SearchLeg{{Origin: "JFK", Destination: "LHR", Date: "2027-03-15"}}, Adults: 1, Children: 2, ChildrenAges: []int{5}, Currency: "USD"}},
		{"missing currency", &nuitee.SearchRatesRequest{Legs: []nuitee.SearchLeg{{Origin: "JFK", Destination: "LHR", Date: "2027-03-15"}}, Adults: 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := client.SearchRates(context.Background(), tc.req); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestStreamRatesAndLargePayload(t *testing.T) {
	// Generate a >100KB payload to verify scanner buffer handles large single-line SSE data.
	longName := strings.Repeat("A", 110*1024)
	chunkJSON := fmt.Sprintf(`{"data":[{"journeys":[{"journeyKey":"k1","segments":[{"segmentKey":"s1","originCode":"JFK","originName":%q,"destinationCode":"LHR","departureTime":"2027-03-15T10:00:00","arrivalTime":"2027-03-15T22:00:00","duration":{"iso8601":"PT7H","minutes":420},"flight":{"marketingNumber":"100"},"carrier":{"marketingCode":"BA"},"stopCount":0}],"offers":[{"offerId":"offer_1","pricing":{"display":{"total":450,"currency":"USD","base":350,"fees":0,"taxes":100}}}],"parameters":{"adults":1}}]}]}`, longName)

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Accept"); got != "text/event-stream" {
			t.Errorf("expected Accept text/event-stream, got %q", got)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprintf(w, ": keepalive\n\nevent: rates-chunk\nid: 1\ndata: %s\n\nevent: rates-complete\ndata: {}\n\n", chunkJSON)
	})

	stream, err := client.StreamRates(context.Background(), &nuitee.SearchRatesRequest{
		Legs:     []nuitee.SearchLeg{{Origin: "JFK", Destination: "LHR", Date: "2027-03-15"}},
		Adults:   1,
		Currency: "USD",
	})
	if err != nil {
		t.Fatalf("StreamRates failed: %v", err)
	}
	defer stream.Close()

	var events []nuitee.StreamEvent[nuitee.SearchRatesResponse]
	for stream.Next() {
		events = append(events, stream.Event())
	}
	if err := stream.Err(); err != nil {
		t.Fatalf("stream error: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 SSE events, got %d", len(events))
	}
	if events[0].Event != "rates-chunk" || events[0].ID != "1" {
		t.Fatalf("unexpected first event metadata: %+v", events[0])
	}
	if len(events[0].Data.Data) != 1 || events[0].Data.Data[0].Journeys[0].Offers[0].OfferID != "offer_1" {
		t.Fatalf("unexpected chunk payload: %+v", events[0].Data)
	}
	if events[1].Event != "rates-complete" || len(events[1].Data.Data) != 0 {
		t.Fatalf("unexpected complete event: %+v", events[1])
	}
}

func TestAPIErrorParsing(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"code":41002,"message":"required search field is missing","description":"field 'Legs' failed validation 'min'","key":"bodyRequest.legs"}}`))
	})

	_, err := client.SearchRates(context.Background(), &nuitee.SearchRatesRequest{
		Legs:     []nuitee.SearchLeg{{Origin: "JFK", Destination: "LHR", Date: "2027-03-15"}},
		Adults:   1,
		Currency: "USD",
	})
	if err == nil {
		t.Fatal("expected API error")
	}

	var apiErr *nuitee.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *nuitee.APIError, got %T", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest || apiErr.Detail == nil || apiErr.Detail.Code != 41002 || apiErr.Detail.Key != "bodyRequest.legs" {
		t.Fatalf("unexpected APIError: %+v", apiErr)
	}
}

func TestVerifyOffer(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/flights/verify" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"data": [{
				"journey": {
					"journeyKey": "26b2fa3085dc22b2",
					"pricing": {"display": {"total": 1423.42, "currency": "USD", "base": 1127.92, "fees": 0, "taxes": 295.5}, "converted": true},
					"baggage": {"hasCarryOnBag": true, "hasCheckedBag": true},
					"fare": {"family": "Economy", "seatsRemaining": 9},
					"passengers": {"adults": 1},
					"seats": {"seatReservation": {"status": "chargeable", "description": "Seat selection available"}},
					"segments": [],
					"terms": {"changeable": false, "refundable": false}
				},
				"changes": {
					"priceChanged": true,
					"messages": ["Price increased from 1400.00 to 1423.42"]
				},
				"externalOffers": [{
					"url": "https://www.google.com/travel/clk/f",
					"postData": "u=abc",
					"providerName": "British Airways",
					"price": {"amount": 106, "currency": "EUR"},
					"type": "airline"
				}]
			}]
		}`))
	})

	includeExt := true
	resp, err := client.VerifyOffer(context.Background(), &nuitee.VerifyOfferRequest{
		OfferID: "offer_123",
		Options: &nuitee.VerifyOptions{
			IncludeExternalOffers: &includeExt,
			ExternalOffersMarket:  "GB",
		},
	})
	if err != nil {
		t.Fatalf("VerifyOffer failed: %v", err)
	}
	if len(resp.Data) != 1 || resp.Data[0].Changes == nil || !resp.Data[0].Changes.PriceChanged {
		t.Fatalf("unexpected verify response: %+v", resp)
	}
	if len(resp.Data[0].ExternalOffers) != 1 || resp.Data[0].ExternalOffers[0].ProviderName != "British Airways" {
		t.Fatalf("unexpected external offers: %+v", resp.Data[0].ExternalOffers)
	}
}

func TestSearchAndStreamMatrix(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/flights/rates/matrix" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Accept") == "text/event-stream" {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("event: matrix-start\ndata: {\"data\":[{\"baseOutboundDate\":\"2027-08-26\",\"cells\":[],\"flexDays\":1,\"roundTrip\":false,\"totalCells\":3}]}\n\nevent: matrix-complete\ndata: {\"data\":[{\"baseOutboundDate\":\"2027-08-26\",\"cells\":[{\"outboundDate\":\"2027-08-26\",\"outboundOffset\":0,\"price\":491.81,\"currency\":\"EUR\",\"success\":true,\"cached\":true}],\"cheapest\":{\"outboundDate\":\"2027-08-26\",\"outboundOffset\":0,\"price\":491.81,\"currency\":\"EUR\",\"success\":true,\"cached\":true},\"currency\":\"EUR\",\"flexDays\":1,\"roundTrip\":false}]}\n\n"))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"baseOutboundDate":"2027-08-26","cells":[{"outboundDate":"2027-08-26","outboundOffset":0,"price":491.81,"currency":"EUR","success":true,"cached":true}],"currency":"EUR","flexDays":1,"roundTrip":false}]}`))
	})

	flex := 1
	req := &nuitee.SearchMatrixRequest{
		Legs:     []nuitee.SearchLeg{{Origin: "LON", Destination: "PAR", Date: "2027-08-26"}},
		Adults:   1,
		Currency: "EUR",
		FlexDays: &flex,
	}

	syncResp, err := client.SearchMatrix(context.Background(), req)
	if err != nil {
		t.Fatalf("SearchMatrix failed: %v", err)
	}
	if len(syncResp.Data) != 1 || *syncResp.Data[0].Cells[0].Price != 491.81 {
		t.Fatalf("unexpected SearchMatrix response: %+v", syncResp)
	}

	stream, err := client.StreamMatrix(context.Background(), req)
	if err != nil {
		t.Fatalf("StreamMatrix failed: %v", err)
	}
	defer stream.Close()

	var names []string
	for stream.Next() {
		names = append(names, stream.Event().Event)
	}
	if err := stream.Err(); err != nil {
		t.Fatalf("StreamMatrix error: %v", err)
	}
	if strings.Join(names, ",") != "matrix-start,matrix-complete" {
		t.Fatalf("unexpected stream events: %v", names)
	}
}

func TestGetBookingLinks(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/flights/booking-links" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"url":"https://www.aa.com/book","providerName":"American","fareName":"Basic Economy","directions":["OUTBOUND"],"price":{"amount":184,"currency":"USD","status":"verified"}}]}`))
	})

	resp, err := client.GetBookingLinks(context.Background(), &nuitee.GetBookingLinksRequest{
		Market:     "US",
		Parameters: nuitee.BookingLinkPassengers{Adults: 1},
		Segments: []nuitee.BookingLinkSegment{{
			Direction:       nuitee.DirectionOutbound,
			OriginCode:      "SFO",
			DestinationCode: "JFK",
			DepartureTime:   "2027-12-13T16:05:00",
			Carrier:         nuitee.BookingLinkCarrier{MarketingCode: "AA"},
			Flight:          nuitee.BookingLinkFlight{MarketingNumber: "148"},
		}},
	})
	if err != nil {
		t.Fatalf("GetBookingLinks failed: %v", err)
	}
	if len(resp.Data) != 1 || resp.Data[0].ProviderName != "American" || resp.Data[0].Price.Amount != 184 {
		t.Fatalf("unexpected booking links response: %+v", resp)
	}
}

func TestAirportsAndAirlinesEndpoints(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/data/flights/airports/":
			if r.URL.Query().Get("q") != "JFK" {
				t.Errorf("unexpected q: %s", r.URL.Query().Get("q"))
			}
			_, _ = w.Write([]byte(`{"data":[{"airports":[{"iata":"JFK","name":"John F Kennedy International Airport","city":"New York","country":"US","hasAirlineService":true}],"count":1}]}`))
		case "/data/flights/airports/iatas":
			_, _ = w.Write([]byte(`{"data":[{"airports":[{"iata":"JFK","name":"John F Kennedy International Airport"}]}]}`))
		case "/data/flights/airports/iatas/JFK":
			_, _ = w.Write([]byte(`{"data":[{"airport":{"iata":"JFK","name":"John F Kennedy International Airport","city":"New York","country":"US"}}]}`))
		case "/data/flights/airlines/":
			if r.URL.Query().Get("alliance") != "oneworld" || r.URL.Query().Get("limit") != "5" {
				t.Errorf("unexpected query: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"data":[{"airlines":[{"iata":"AA","name":"American Airlines","active":true,"alliance":"oneworld"}]}]}`))
		case "/data/flights/airlines/iatas/":
			_, _ = w.Write([]byte(`{"data":[{"airlines":[{"iata":"AA","name":"American Airlines"}]}]}`))
		case "/data/flights/airlines/iatas/AA":
			_, _ = w.Write([]byte(`{"data":[{"airline":{"iata":"AA","name":"American Airlines","active":true}}]}`))
		default:
			t.Fatalf("unexpected request path: %s", r.URL.Path)
		}
	})

	ctx := context.Background()

	airports, err := client.SearchAirports(ctx, "JFK")
	if err != nil || len(airports.Data) != 1 || airports.Data[0].Count != 1 {
		t.Fatalf("SearchAirports failed: resp=%+v err=%v", airports, err)
	}

	airportIATAs, err := client.ListAirportIATAs(ctx, "JFK")
	if err != nil || len(airportIATAs.Data[0].Airports) != 1 {
		t.Fatalf("ListAirportIATAs failed: resp=%+v err=%v", airportIATAs, err)
	}

	airport, err := client.GetAirportByIATA(ctx, "jfk")
	if err != nil || airport.Data[0].Airport.IATA != "JFK" {
		t.Fatalf("GetAirportByIATA failed: resp=%+v err=%v", airport, err)
	}

	activeOnly := true
	airlines, err := client.ListAirlines(ctx, &nuitee.ListAirlinesOptions{
		Query:      "American",
		Limit:      5,
		ActiveOnly: &activeOnly,
		Alliance:   "oneworld",
	})
	if err != nil || airlines.Data[0].Airlines[0].IATA != "AA" {
		t.Fatalf("ListAirlines failed: resp=%+v err=%v", airlines, err)
	}

	airlineIATAs, err := client.ListAirlineIATAs(ctx, &activeOnly)
	if err != nil || airlineIATAs.Data[0].Airlines[0].IATA != "AA" {
		t.Fatalf("ListAirlineIATAs failed: resp=%+v err=%v", airlineIATAs, err)
	}

	airline, err := client.GetAirlineByIATA(ctx, "aa")
	if err != nil || airline.Data[0].Airline.IATA != "AA" {
		t.Fatalf("GetAirlineByIATA failed: resp=%+v err=%v", airline, err)
	}
}
