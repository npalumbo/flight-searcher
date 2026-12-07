package nuitee

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

const flightsBookingLinksPath = "/flights/booking-links"

// BookingLinkPassengers specifies passenger counts for a booking-link lookup.
type BookingLinkPassengers struct {
	Adults   int `json:"adults"`
	Children int `json:"children,omitempty"`
	Infants  int `json:"infants,omitempty"`
}

// BookingLinkCarrier identifies the marketing carrier for a booking-link segment.
type BookingLinkCarrier struct {
	MarketingCode string `json:"marketingCode"`
}

// BookingLinkFlight identifies the marketing flight number (without carrier prefix).
type BookingLinkFlight struct {
	MarketingNumber string `json:"marketingNumber"`
}

// BookingLinkSegment describes a single non-stop segment for POST /flights/booking-links.
type BookingLinkSegment struct {
	Direction       Direction          `json:"direction"`
	OriginCode      string             `json:"originCode"`
	DestinationCode string             `json:"destinationCode"`
	DepartureTime   string             `json:"departureTime"`
	Carrier         BookingLinkCarrier `json:"carrier"`
	Flight          BookingLinkFlight  `json:"flight"`
}

// GetBookingLinksRequest is the request payload for POST /flights/booking-links.
type GetBookingLinksRequest struct {
	Market     string                `json:"market,omitempty"`
	Parameters BookingLinkPassengers `json:"parameters"`
	Segments   []BookingLinkSegment  `json:"segments"`
}

// BookingLinkPrice describes the airline price returned alongside a booking link.
type BookingLinkPrice struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
	Status   string  `json:"status"`
}

// BookingLink represents a direct airline website booking URL for a selected flight.
type BookingLink struct {
	URL          string           `json:"url"`
	ProviderName string           `json:"providerName"`
	FareName     string           `json:"fareName,omitempty"`
	Directions   []Direction      `json:"directions,omitempty"`
	Price        BookingLinkPrice `json:"price"`
}

// GetBookingLinksResponse is the response envelope for POST /flights/booking-links.
type GetBookingLinksResponse struct {
	Data []BookingLink `json:"data"`
}

func (r *GetBookingLinksRequest) validate() error {
	if r == nil {
		return errors.New("nuitee: booking links request is required")
	}
	if r.Parameters.Adults < 1 || r.Parameters.Adults > 9 {
		return errors.New("nuitee: parameters.adults must be between 1 and 9")
	}
	if r.Parameters.Children < 0 || r.Parameters.Infants < 0 {
		return errors.New("nuitee: children and infants must be >= 0")
	}
	if len(r.Segments) == 0 {
		return errors.New("nuitee: at least one segment is required")
	}
	for i, seg := range r.Segments {
		if seg.Direction != DirectionOutbound && seg.Direction != DirectionInbound {
			return fmt.Errorf("nuitee: segments[%d].direction must be OUTBOUND or INBOUND", i)
		}
		if strings.TrimSpace(seg.OriginCode) == "" || strings.TrimSpace(seg.DestinationCode) == "" {
			return fmt.Errorf("nuitee: segments[%d] originCode and destinationCode are required", i)
		}
		if strings.TrimSpace(seg.DepartureTime) == "" {
			return fmt.Errorf("nuitee: segments[%d].departureTime is required", i)
		}
		if strings.TrimSpace(seg.Carrier.MarketingCode) == "" {
			return fmt.Errorf("nuitee: segments[%d].carrier.marketingCode is required", i)
		}
		if strings.TrimSpace(seg.Flight.MarketingNumber) == "" {
			return fmt.Errorf("nuitee: segments[%d].flight.marketingNumber is required", i)
		}
	}
	return nil
}

// GetBookingLinks returns airline website URLs for a selected flight from a rates result.
func (c *Client) GetBookingLinks(ctx context.Context, req *GetBookingLinksRequest) (*GetBookingLinksResponse, error) {
	if err := req.validate(); err != nil {
		return nil, err
	}
	var resp GetBookingLinksResponse
	if err := c.doJSON(ctx, http.MethodPost, flightsBookingLinksPath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
