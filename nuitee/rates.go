package nuitee

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

const (
	flightsRatesPath = "/flights/rates"
)

// SearchLegFilters defines optional per-leg filters overriding global filters for that leg.
type SearchLegFilters struct {
	DepartureTimeAfter        string   `json:"departureTimeAfter,omitempty"`
	DepartureTimeBefore       string   `json:"departureTimeBefore,omitempty"`
	ArrivalTimeAfter          string   `json:"arrivalTimeAfter,omitempty"`
	ArrivalTimeBefore         string   `json:"arrivalTimeBefore,omitempty"`
	ExcludeConnectionAirports []string `json:"excludeConnectionAirports,omitempty"`
	ExcludeAirlines           []string `json:"excludeAirlines,omitempty"`
	ExcludeOvernight          *bool    `json:"excludeOvernight,omitempty"`
	FlightNumbers             []string `json:"flightNumbers,omitempty"`
	FlightNumbersMatch        string   `json:"flightNumbersMatch,omitempty"`
	MaxDuration               *int     `json:"maxDuration,omitempty"`
	MaxStops                  *int     `json:"maxStops,omitempty"`
}

// SearchLeg defines one leg of a one-way, round-trip, or multi-city itinerary.
type SearchLeg struct {
	Origin      string            `json:"origin"`
	Destination string            `json:"destination"`
	Date        string            `json:"date"`
	Direction   Direction         `json:"direction,omitempty"`
	Filters     *SearchLegFilters `json:"filters,omitempty"`
}

// SearchLegDurationFilter constrains elapsed duration for a single direction.
type SearchLegDurationFilter struct {
	Direction  Direction `json:"direction"`
	MaxMinutes int       `json:"maxMinutes"`
}

// SearchFilters defines global filters applied across the search request.
type SearchFilters struct {
	ArrivalTimeBefore         string                    `json:"arrivalTimeBefore,omitempty"`
	DepartureTimeBefore       string                    `json:"departureTimeBefore,omitempty"`
	CabinClass                CabinClass                `json:"cabinClass,omitempty"`
	CabinClassMatch           string                    `json:"cabinClassMatch,omitempty"`
	ChangeableOnly            *bool                     `json:"changeableOnly,omitempty"`
	ExcludeConnectionAirports []string                  `json:"excludeConnectionAirports,omitempty"`
	ExcludeAirlines           []string                  `json:"excludeAirlines,omitempty"`
	ExcludeOvernight          *bool                     `json:"excludeOvernight,omitempty"`
	FlightNumbers             []string                  `json:"flightNumbers,omitempty"`
	FlightNumbersMatch        string                    `json:"flightNumbersMatch,omitempty"`
	IncludesCarryOnBag        *bool                     `json:"includesCarryOnBag,omitempty"`
	IncludesCheckedBag        *bool                     `json:"includesCheckedBag,omitempty"`
	LegDurations              []SearchLegDurationFilter `json:"legDurations,omitempty"`
	MaxDuration               *int                      `json:"maxDuration,omitempty"`
	MaxPrice                  *float64                  `json:"maxPrice,omitempty"`
	MinPrice                  *float64                  `json:"minPrice,omitempty"`
	MaxStops                  *int                      `json:"maxStops,omitempty"`
	RefundableOnly            *bool                     `json:"refundableOnly,omitempty"`
	PreBookingSeatsAllowed    *bool                     `json:"preBookingSeatsAllowed,omitempty"`
	ShowCheapestOfferOnly     *bool                     `json:"showCheapestOfferOnly,omitempty"`
}

// SearchSort specifies sorting preferences for flight search results.
type SearchSort struct {
	SortBy    SortBy    `json:"sortBy,omitempty"`
	SortOrder SortOrder `json:"sortOrder,omitempty"`
}

// SearchRatesRequest is the request payload for POST /flights/rates.
type SearchRatesRequest struct {
	Legs         []SearchLeg    `json:"legs"`
	Adults       int            `json:"adults"`
	Children     int            `json:"children,omitempty"`
	Infants      int            `json:"infants,omitempty"`
	ChildrenAges []int          `json:"childrenAges,omitempty"`
	InfantAges   []int          `json:"infantAges,omitempty"`
	CabinClass   CabinClass     `json:"cabinClass,omitempty"`
	Currency     string         `json:"currency"`
	Country      string         `json:"country,omitempty"`
	Margin       *Margin        `json:"margin,omitempty"`
	Filters      *SearchFilters `json:"filters,omitempty"`
	Sort         *SearchSort    `json:"sort,omitempty"`
	SessionID    string         `json:"sessionId,omitempty"`
}

// SearchRatesResultSet holds one provider batch of journeys and metadata.
type SearchRatesResultSet struct {
	Journeys     []FlightJourney     `json:"journeys"`
	SortMetadata *FlightSortMetadata `json:"sortMetadata,omitempty"`
	SearchID     string              `json:"searchId,omitempty"`
	SessionID    string              `json:"sessionId,omitempty"`
}

// SearchRatesResponse is the response envelope for POST /flights/rates.
type SearchRatesResponse struct {
	Data []SearchRatesResultSet `json:"data"`
}

func validateLegsAndPassengers(legs []SearchLeg, adults, children, infants int, childrenAges, infantAges []int, currency string) error {
	if len(legs) == 0 {
		return errors.New("nuitee: at least one search leg is required")
	}
	for i, leg := range legs {
		if strings.TrimSpace(leg.Origin) == "" {
			return fmt.Errorf("nuitee: legs[%d].origin is required", i)
		}
		if strings.TrimSpace(leg.Destination) == "" {
			return fmt.Errorf("nuitee: legs[%d].destination is required", i)
		}
		if strings.TrimSpace(leg.Date) == "" {
			return fmt.Errorf("nuitee: legs[%d].date is required", i)
		}
	}
	if adults < 1 {
		return errors.New("nuitee: adults must be >= 1")
	}
	if children < 0 || infants < 0 {
		return errors.New("nuitee: children and infants must be >= 0")
	}
	if infants > adults {
		return errors.New("nuitee: infants cannot exceed adults")
	}
	if len(childrenAges) > 0 && len(childrenAges) != children {
		return errors.New("nuitee: childrenAges length must match children count")
	}
	if len(infantAges) > 0 && len(infantAges) != infants {
		return errors.New("nuitee: infantAges length must match infants count")
	}
	if strings.TrimSpace(currency) == "" {
		return errors.New("nuitee: currency is required")
	}
	return nil
}

func (r *SearchRatesRequest) validate() error {
	if r == nil {
		return errors.New("nuitee: search rates request is required")
	}
	return validateLegsAndPassengers(r.Legs, r.Adults, r.Children, r.Infants, r.ChildrenAges, r.InfantAges, r.Currency)
}

// SearchRates searches for available flights with real-time pricing from multiple providers.
func (c *Client) SearchRates(ctx context.Context, req *SearchRatesRequest) (*SearchRatesResponse, error) {
	if err := req.validate(); err != nil {
		return nil, err
	}
	var resp SearchRatesResponse
	if err := c.doJSON(ctx, http.MethodPost, flightsRatesPath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// StreamRates opens a Server-Sent Events stream for POST /flights/rates (`Accept: text/event-stream`),
// yielding incremental `rates-chunk` events followed by a final `rates-complete` event.
// Callers must Close the returned Stream when done.
func (c *Client) StreamRates(ctx context.Context, req *SearchRatesRequest) (*Stream[SearchRatesResponse], error) {
	if err := req.validate(); err != nil {
		return nil, err
	}
	resp, err := c.doSSE(ctx, http.MethodPost, flightsRatesPath, req)
	if err != nil {
		return nil, err
	}
	return newStream[SearchRatesResponse](resp), nil
}
