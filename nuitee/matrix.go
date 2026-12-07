package nuitee

import (
	"context"
	"errors"
	"net/http"
)

const flightsMatrixPath = "/flights/rates/matrix"

// SearchMatrixRequest is the request payload for POST /flights/rates/matrix.
// Matrix search supports one-way (1 leg) or round-trip (2 legs) itineraries only.
type SearchMatrixRequest struct {
	Legs       []SearchLeg    `json:"legs"`
	Adults     int            `json:"adults"`
	Children   int            `json:"children,omitempty"`
	Infants    int            `json:"infants,omitempty"`
	Currency   string         `json:"currency"`
	Country    string         `json:"country,omitempty"`
	Margin     *Margin        `json:"margin,omitempty"`
	FlexDays   *int           `json:"flexDays,omitempty"`
	Filters    *SearchFilters `json:"filters,omitempty"`
	Sort       *SearchSort    `json:"sort,omitempty"`
}

// FlightMatrixCell represents the cheapest-fare summary for one departure/return date combination.
type FlightMatrixCell struct {
	OutboundDate   string   `json:"outboundDate"`
	OutboundOffset int      `json:"outboundOffset"`
	ReturnDate     *string  `json:"returnDate,omitempty"`
	ReturnOffset   *int     `json:"returnOffset,omitempty"`
	Price          *float64 `json:"price,omitempty"`
	Currency       *string  `json:"currency,omitempty"`
	Success        bool     `json:"success"`
	Cached         bool     `json:"cached"`
	Error          *string  `json:"error,omitempty"`
}

// FlightMatrixData holds the flexible-date price matrix grid and global cheapest cell.
type FlightMatrixData struct {
	BaseOutboundDate string             `json:"baseOutboundDate"`
	BaseReturnDate   *string            `json:"baseReturnDate,omitempty"`
	Cells            []FlightMatrixCell `json:"cells"`
	Cheapest         *FlightMatrixCell  `json:"cheapest,omitempty"`
	Currency         *string            `json:"currency,omitempty"`
	FlexDays         int                `json:"flexDays"`
	RoundTrip        bool               `json:"roundTrip"`
	TotalCells       *int               `json:"totalCells,omitempty"`
}

// SearchMatrixResponse is the response envelope for POST /flights/rates/matrix.
type SearchMatrixResponse struct {
	Data []FlightMatrixData `json:"data"`
}

func (r *SearchMatrixRequest) validate() error {
	if r == nil {
		return errors.New("nuitee: search matrix request is required")
	}
	if err := validateLegsAndPassengers(r.Legs, r.Adults, r.Children, r.Infants, nil, nil, r.Currency); err != nil {
		return err
	}
	if len(r.Legs) > 2 {
		return errors.New("nuitee: matrix search supports 1 or 2 legs only")
	}
	if r.FlexDays != nil && (*r.FlexDays < 1 || *r.FlexDays > 3) {
		return errors.New("nuitee: flexDays must be between 1 and 3")
	}
	return nil
}

// SearchMatrix searches the cheapest fare for each date combination within +/- flexDays.
func (c *Client) SearchMatrix(ctx context.Context, req *SearchMatrixRequest) (*SearchMatrixResponse, error) {
	if err := req.validate(); err != nil {
		return nil, err
	}
	var resp SearchMatrixResponse
	if err := c.doJSON(ctx, http.MethodPost, flightsMatrixPath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// StreamMatrix opens a Server-Sent Events stream for POST /flights/rates/matrix (`Accept: text/event-stream`),
// yielding `matrix-start`, `matrix-chunk`, and `matrix-complete` events.
// Callers must Close the returned Stream when done.
func (c *Client) StreamMatrix(ctx context.Context, req *SearchMatrixRequest) (*Stream[SearchMatrixResponse], error) {
	if err := req.validate(); err != nil {
		return nil, err
	}
	resp, err := c.doSSE(ctx, http.MethodPost, flightsMatrixPath, req)
	if err != nil {
		return nil, err
	}
	return newStream[SearchMatrixResponse](resp), nil
}
