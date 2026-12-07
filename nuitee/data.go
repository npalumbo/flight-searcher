package nuitee

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const (
	airportsSearchPath = "/data/flights/airports/"
	airportsIATAsPath  = "/data/flights/airports/iatas"
	airlinesListPath   = "/data/flights/airlines/"
	airlinesIATAsPath  = "/data/flights/airlines/iatas/"
)

// Airport represents detailed airport metadata returned by the Airports endpoints.
type Airport struct {
	City              string  `json:"city"`
	Country           string  `json:"country"`
	IATA              string  `json:"iata"`
	ICAO              string  `json:"icao,omitempty"`
	Lat               float64 `json:"lat"`
	Lon               float64 `json:"lon"`
	Name              string  `json:"name"`
	State             string  `json:"state,omitempty"`
	TZ                string  `json:"tz,omitempty"`
	HasAirlineService *bool   `json:"hasAirlineService,omitempty"`
}

// AirportIATA is a lightweight airport code/name pair for autocomplete and validation.
type AirportIATA struct {
	IATA string `json:"iata"`
	Name string `json:"name"`
}

// SearchAirportsResultSet holds matching airports and count.
type SearchAirportsResultSet struct {
	Airports []Airport `json:"airports"`
	Count    int       `json:"count"`
}

// SearchAirportsResponse is the response envelope for GET /data/flights/airports.
type SearchAirportsResponse struct {
	Data []SearchAirportsResultSet `json:"data"`
}

// ListAirportIATAsResultSet holds lightweight airport IATA entries.
type ListAirportIATAsResultSet struct {
	Airports []AirportIATA `json:"airports"`
}

// ListAirportIATAsResponse is the response envelope for GET /data/flights/airports/iatas.
type ListAirportIATAsResponse struct {
	Data []ListAirportIATAsResultSet `json:"data"`
}

// GetAirportResultSet holds a single airport lookup result.
type GetAirportResultSet struct {
	Airport Airport `json:"airport"`
}

// GetAirportResponse is the response envelope for GET /data/flights/airports/iatas/{iataCode}.
type GetAirportResponse struct {
	Data []GetAirportResultSet `json:"data"`
}

// Airline represents full airline metadata returned by the Airlines endpoints.
type Airline struct {
	Active   bool   `json:"active"`
	Alliance string `json:"alliance,omitempty"`
	Callsign string `json:"callsign,omitempty"`
	Country  string `json:"country,omitempty"`
	IATA     string `json:"iata"`
	ICAO     string `json:"icao,omitempty"`
	Logo     string `json:"logo,omitempty"`
	Name     string `json:"name"`
}

// AirlineIATA is a lightweight airline code/name pair.
type AirlineIATA struct {
	IATA string `json:"iata"`
	Name string `json:"name"`
}

// ListAirlinesOptions filters results from ListAirlines.
type ListAirlinesOptions struct {
	Query      string
	Limit      int
	ActiveOnly *bool
	Alliance   string
}

// ListAirlinesResultSet holds matching airlines.
type ListAirlinesResultSet struct {
	Airlines []Airline `json:"airlines"`
}

// ListAirlinesResponse is the response envelope for GET /data/flights/airlines.
type ListAirlinesResponse struct {
	Data []ListAirlinesResultSet `json:"data"`
}

// ListAirlineIATAsResultSet holds lightweight airline IATA entries.
type ListAirlineIATAsResultSet struct {
	Airlines []AirlineIATA `json:"airlines"`
}

// ListAirlineIATAsResponse is the response envelope for GET /data/flights/airlines/iatas.
type ListAirlineIATAsResponse struct {
	Data []ListAirlineIATAsResultSet `json:"data"`
}

// GetAirlineResultSet holds a single airline lookup result.
type GetAirlineResultSet struct {
	Airline Airline `json:"airline"`
}

// GetAirlineResponse is the response envelope for GET /data/flights/airlines/iatas/{iataCode}.
type GetAirlineResponse struct {
	Data []GetAirlineResultSet `json:"data"`
}

// SearchAirports searches airports by name, city, or IATA code (minimum 2 characters).
func (c *Client) SearchAirports(ctx context.Context, query string) (*SearchAirportsResponse, error) {
	q := strings.TrimSpace(query)
	if len(q) < 2 {
		return nil, errors.New("nuitee: airport search query must be at least 2 characters")
	}
	params := url.Values{"q": {q}}
	var resp SearchAirportsResponse
	if err := c.doJSON(ctx, http.MethodGet, airportsSearchPath, params, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListAirportIATAs returns lightweight airport IATA codes and names matching query.
func (c *Client) ListAirportIATAs(ctx context.Context, query string) (*ListAirportIATAsResponse, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, errors.New("nuitee: airport IATA query is required")
	}
	params := url.Values{"q": {q}}
	var resp ListAirportIATAsResponse
	if err := c.doJSON(ctx, http.MethodGet, airportsIATAsPath, params, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetAirportByIATA retrieves full details for an airport by its 3-letter IATA code.
func (c *Client) GetAirportByIATA(ctx context.Context, iataCode string) (*GetAirportResponse, error) {
	code := strings.ToUpper(strings.TrimSpace(iataCode))
	if code == "" {
		return nil, errors.New("nuitee: airport iataCode is required")
	}
	path := airportsIATAsPath + "/" + url.PathEscape(code)
	var resp GetAirportResponse
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListAirlines retrieves airlines with optional filtering by query, limit, activeOnly, and alliance.
func (c *Client) ListAirlines(ctx context.Context, opts *ListAirlinesOptions) (*ListAirlinesResponse, error) {
	params := url.Values{}
	if opts != nil {
		if q := strings.TrimSpace(opts.Query); q != "" {
			params.Set("q", q)
		}
		if opts.Limit > 0 {
			params.Set("limit", strconv.Itoa(opts.Limit))
		}
		if opts.ActiveOnly != nil {
			params.Set("activeOnly", strconv.FormatBool(*opts.ActiveOnly))
		}
		if alliance := strings.TrimSpace(opts.Alliance); alliance != "" {
			params.Set("alliance", alliance)
		}
	}
	var resp ListAirlinesResponse
	if err := c.doJSON(ctx, http.MethodGet, airlinesListPath, params, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListAirlineIATAs retrieves lightweight airline IATA codes and names.
func (c *Client) ListAirlineIATAs(ctx context.Context, activeOnly *bool) (*ListAirlineIATAsResponse, error) {
	params := url.Values{}
	if activeOnly != nil {
		params.Set("activeOnly", strconv.FormatBool(*activeOnly))
	}
	var resp ListAirlineIATAsResponse
	if err := c.doJSON(ctx, http.MethodGet, airlinesIATAsPath, params, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetAirlineByIATA retrieves full details for an airline by its 2-letter IATA code.
func (c *Client) GetAirlineByIATA(ctx context.Context, iataCode string) (*GetAirlineResponse, error) {
	code := strings.ToUpper(strings.TrimSpace(iataCode))
	if code == "" {
		return nil, errors.New("nuitee: airline iataCode is required")
	}
	path := "/data/flights/airlines/iatas/" + url.PathEscape(code)
	var resp GetAirlineResponse
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
