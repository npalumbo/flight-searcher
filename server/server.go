// Package server provides the HTTP backend serving the flight search API and frontend assets.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"

	"flight-searcher/nuitee"
)

// FlightService defines the Nuitee client operations used by the HTTP handlers.
type FlightService interface {
	SearchAirports(ctx context.Context, query string) (*nuitee.SearchAirportsResponse, error)
	ListAirlines(ctx context.Context, opts *nuitee.ListAirlinesOptions) (*nuitee.ListAirlinesResponse, error)
	SearchRates(ctx context.Context, req *nuitee.SearchRatesRequest) (*nuitee.SearchRatesResponse, error)
	StreamRates(ctx context.Context, req *nuitee.SearchRatesRequest) (*nuitee.Stream[nuitee.SearchRatesResponse], error)
	VerifyOffer(ctx context.Context, req *nuitee.VerifyOfferRequest) (*nuitee.VerifyOfferResponse, error)
	SearchMatrix(ctx context.Context, req *nuitee.SearchMatrixRequest) (*nuitee.SearchMatrixResponse, error)
	GetBookingLinks(ctx context.Context, req *nuitee.GetBookingLinksRequest) (*nuitee.GetBookingLinksResponse, error)
}

// NewHandler builds an http.Handler wiring all /api/* routes and static frontend assets.
func NewHandler(svc FlightService, staticFS fs.FS) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /api/airports", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		resp, err := svc.SearchAirports(r.Context(), q)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, resp)
	})

	mux.HandleFunc("GET /api/airlines", func(w http.ResponseWriter, r *http.Request) {
		active := true
		resp, err := svc.ListAirlines(r.Context(), &nuitee.ListAirlinesOptions{
			Query:      r.URL.Query().Get("q"),
			Limit:      25,
			ActiveOnly: &active,
		})
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, resp)
	})

	mux.HandleFunc("POST /api/rates", func(w http.ResponseWriter, r *http.Request) {
		var req nuitee.SearchRatesRequest
		if err := decodeJSON(r, &req); err != nil {
			writeErrorJSON(w, http.StatusBadRequest, err.Error())
			return
		}
		resp, err := svc.SearchRates(r.Context(), &req)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, resp)
	})

	mux.HandleFunc("POST /api/rates/stream", func(w http.ResponseWriter, r *http.Request) {
		var req nuitee.SearchRatesRequest
		if err := decodeJSON(r, &req); err != nil {
			writeErrorJSON(w, http.StatusBadRequest, err.Error())
			return
		}

		stream, err := svc.StreamRates(r.Context(), &req)
		if err != nil {
			writeError(w, err)
			return
		}
		defer stream.Close()

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")

		flusher, hasFlusher := w.(http.Flusher)

		for stream.Next() {
			ev := stream.Event()
			if ev.StreamError != nil {
				payload, _ := json.Marshal(map[string]any{"error": ev.StreamError.Detail, "message": ev.StreamError.Error()})
				fmt.Fprintf(w, "event: error\ndata: %s\n\n", payload)
				if hasFlusher {
					flusher.Flush()
				}
				continue
			}

			payload := ev.RawData
			if len(payload) == 0 {
				payload = []byte("{}")
			}
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", ev.Event, payload)
			if hasFlusher {
				flusher.Flush()
			}
		}

		if err := stream.Err(); err != nil && !errors.Is(err, context.Canceled) {
			payload, _ := json.Marshal(map[string]string{"message": err.Error()})
			fmt.Fprintf(w, "event: error\ndata: %s\n\n", payload)
			if hasFlusher {
				flusher.Flush()
			}
		}
	})

	mux.HandleFunc("POST /api/verify", func(w http.ResponseWriter, r *http.Request) {
		var req nuitee.VerifyOfferRequest
		if err := decodeJSON(r, &req); err != nil {
			writeErrorJSON(w, http.StatusBadRequest, err.Error())
			return
		}
		resp, err := svc.VerifyOffer(r.Context(), &req)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, resp)
	})

	mux.HandleFunc("POST /api/matrix", func(w http.ResponseWriter, r *http.Request) {
		var req nuitee.SearchMatrixRequest
		if err := decodeJSON(r, &req); err != nil {
			writeErrorJSON(w, http.StatusBadRequest, err.Error())
			return
		}
		resp, err := svc.SearchMatrix(r.Context(), &req)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, resp)
	})

	mux.HandleFunc("POST /api/booking-links", func(w http.ResponseWriter, r *http.Request) {
		var req nuitee.GetBookingLinksRequest
		if err := decodeJSON(r, &req); err != nil {
			writeErrorJSON(w, http.StatusBadRequest, err.Error())
			return
		}
		resp, err := svc.GetBookingLinks(r.Context(), &req)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, resp)
	})

	if staticFS != nil {
		fileServer := http.FileServer(http.FS(staticFS))
		mux.Handle("/", fileServer)
	}

	return mux
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("invalid JSON request: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErrorJSON(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]any{
			"code":    status,
			"message": msg,
		},
	})
}

func writeError(w http.ResponseWriter, err error) {
	var apiErr *nuitee.APIError
	if errors.As(err, &apiErr) {
		status := apiErr.StatusCode
		if status < 400 || status > 599 {
			status = http.StatusBadGateway
		}
		if apiErr.Detail != nil {
			writeJSON(w, status, map[string]any{"error": apiErr.Detail})
			return
		}
		writeErrorJSON(w, status, apiErr.Error())
		return
	}
	writeErrorJSON(w, http.StatusBadRequest, err.Error())
}
