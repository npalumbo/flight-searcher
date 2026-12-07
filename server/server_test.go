package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"flight-searcher/nuitee"
	"flight-searcher/server"
	"flight-searcher/web"
)

type stubService struct {
	airportsFn func(context.Context, string) (*nuitee.SearchAirportsResponse, error)
	ratesFn    func(context.Context, *nuitee.SearchRatesRequest) (*nuitee.SearchRatesResponse, error)
	streamFn   func(context.Context, *nuitee.SearchRatesRequest) (*nuitee.Stream[nuitee.SearchRatesResponse], error)
	verifyFn   func(context.Context, *nuitee.VerifyOfferRequest) (*nuitee.VerifyOfferResponse, error)
	matrixFn   func(context.Context, *nuitee.SearchMatrixRequest) (*nuitee.SearchMatrixResponse, error)
	linksFn    func(context.Context, *nuitee.GetBookingLinksRequest) (*nuitee.GetBookingLinksResponse, error)
}

func (s *stubService) SearchAirports(ctx context.Context, q string) (*nuitee.SearchAirportsResponse, error) {
	return s.airportsFn(ctx, q)
}

func (s *stubService) ListAirlines(context.Context, *nuitee.ListAirlinesOptions) (*nuitee.ListAirlinesResponse, error) {
	return &nuitee.ListAirlinesResponse{}, nil
}

func (s *stubService) SearchRates(ctx context.Context, req *nuitee.SearchRatesRequest) (*nuitee.SearchRatesResponse, error) {
	return s.ratesFn(ctx, req)
}

func (s *stubService) StreamRates(ctx context.Context, req *nuitee.SearchRatesRequest) (*nuitee.Stream[nuitee.SearchRatesResponse], error) {
	return s.streamFn(ctx, req)
}

func (s *stubService) VerifyOffer(ctx context.Context, req *nuitee.VerifyOfferRequest) (*nuitee.VerifyOfferResponse, error) {
	return s.verifyFn(ctx, req)
}

func (s *stubService) SearchMatrix(ctx context.Context, req *nuitee.SearchMatrixRequest) (*nuitee.SearchMatrixResponse, error) {
	return s.matrixFn(ctx, req)
}

func (s *stubService) GetBookingLinks(ctx context.Context, req *nuitee.GetBookingLinksRequest) (*nuitee.GetBookingLinksResponse, error) {
	return s.linksFn(ctx, req)
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestServerEndpoints(t *testing.T) {
	stub := &stubService{
		airportsFn: func(_ context.Context, q string) (*nuitee.SearchAirportsResponse, error) {
			return &nuitee.SearchAirportsResponse{
				Data: []nuitee.SearchAirportsResultSet{{
					Count:    1,
					Airports: []nuitee.Airport{{IATA: "SVQ", Name: "Seville Airport", City: "Seville", Country: "ES"}},
				}},
			}, nil
		},
		ratesFn: func(_ context.Context, req *nuitee.SearchRatesRequest) (*nuitee.SearchRatesResponse, error) {
			return &nuitee.SearchRatesResponse{
				Data: []nuitee.SearchRatesResultSet{{SearchID: "s1"}},
			}, nil
		},
		verifyFn: func(_ context.Context, req *nuitee.VerifyOfferRequest) (*nuitee.VerifyOfferResponse, error) {
			return nil, &nuitee.APIError{
				StatusCode: http.StatusNotFound,
				Detail:     &nuitee.ErrorDetail{Code: 42004, Message: "offer expired"},
			}
		},
		matrixFn: func(_ context.Context, req *nuitee.SearchMatrixRequest) (*nuitee.SearchMatrixResponse, error) {
			return &nuitee.SearchMatrixResponse{}, nil
		},
		linksFn: func(_ context.Context, req *nuitee.GetBookingLinksRequest) (*nuitee.GetBookingLinksResponse, error) {
			return &nuitee.GetBookingLinksResponse{}, nil
		},
	}

	h := server.NewHandler(stub, web.Assets)

	t.Run("serves embedded index.html", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Flights") {
			t.Fatalf("unexpected index response: code=%d", rec.Code)
		}
	})

	t.Run("GET /api/airports", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/airports?q=Seville", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		var resp nuitee.SearchAirportsResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		if len(resp.Data) != 1 || resp.Data[0].Airports[0].IATA != "SVQ" {
			t.Fatalf("unexpected airports payload: %+v", resp)
		}
	})

	t.Run("POST /api/verify propagates APIError status", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/verify", strings.NewReader(`{"offerId":"expired"}`))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("POST /api/rates rejects malformed JSON", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/rates", strings.NewReader(`{bad`))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})
}

func TestServerSSEStreamProxy(t *testing.T) {
	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			rec := httptest.NewRecorder()
			rec.Header().Set("Content-Type", "text/event-stream")
			_, _ = rec.WriteString("event: rates-complete\ndata: {\"data\":[{\"journeys\":[]}]}\n\n")
			return rec.Result(), nil
		}),
	}
	client, err := nuitee.NewClient("sand_test",
		nuitee.WithBaseURL("https://example.invalid"),
		nuitee.WithHTTPClient(httpClient),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	h := server.NewHandler(client, fstest.MapFS{})
	req := httptest.NewRequest(http.MethodPost, "/api/rates/stream", strings.NewReader(`{"legs":[{"origin":"SVQ","destination":"EZE","date":"2027-03-15"}],"adults":1,"currency":"EUR"}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("expected text/event-stream, got %q", ct)
	}
	if !strings.Contains(rec.Body.String(), "event: rates-complete") {
		t.Fatalf("expected rates-complete SSE event, got %q", rec.Body.String())
	}
}
