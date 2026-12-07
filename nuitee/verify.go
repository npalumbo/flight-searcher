package nuitee

import (
	"context"
	"errors"
	"net/http"
	"strings"
)

const flightsVerifyPath = "/flights/verify"

// VerifyOptions holds optional modifiers forwarded during offer verification.
type VerifyOptions struct {
	IncludeExternalOffers *bool  `json:"includeExternalOffers,omitempty"`
	ExternalOffersMarket  string `json:"externalOffersMarket,omitempty"`
}

// VerifyOfferRequest is the request payload for POST /flights/verify.
type VerifyOfferRequest struct {
	OfferID   string         `json:"offerId"`
	SessionID string         `json:"sessionId,omitempty"`
	Options   *VerifyOptions `json:"options,omitempty"`
}

// FlightChangesPricing compares original search pricing with verified offer pricing.
type FlightChangesPricing struct {
	Old FlightOfferPricing `json:"old"`
	New FlightOfferPricing `json:"new"`
}

// FlightVerifyChanges reports differences detected between search and verification.
type FlightVerifyChanges struct {
	CabinChanged  bool                  `json:"cabinChanged"`
	FareChanged   bool                  `json:"fareChanged"`
	Messages      []string              `json:"messages,omitempty"`
	NewCabin      *string               `json:"newCabin,omitempty"`
	NewFareClass  *string               `json:"newFareClass,omitempty"`
	NewFareFamily *string               `json:"newFareFamily,omitempty"`
	OldCabin      *string               `json:"oldCabin,omitempty"`
	OldFareClass  *string               `json:"oldFareClass,omitempty"`
	OldFareFamily *string               `json:"oldFareFamily,omitempty"`
	PriceChanged  bool                  `json:"priceChanged"`
	Pricing       *FlightChangesPricing `json:"pricing,omitempty"`
}

// FlightSeatOption describes availability and pricing for a seat option.
type FlightSeatOption struct {
	Description string             `json:"description,omitempty"`
	Status      string             `json:"status"`
	Pricing     *FlightItemPricing `json:"pricing,omitempty"`
}

// FlightSeats describes seat selection options on a verified offer.
type FlightSeats struct {
	ExtraRoom       *FlightSeatOption `json:"extraRoom,omitempty"`
	SeatReservation *FlightSeatOption `json:"seatReservation,omitempty"`
}

// FlightVerifyJourney contains the verified journey details returned by POST /flights/verify.
type FlightVerifyJourney struct {
	JourneyKey               string                 `json:"journeyKey"`
	OfferID                  string                 `json:"offerId,omitempty"`
	Expiration               string                 `json:"expiration,omitempty"`
	Timestamp                string                 `json:"timestamp,omitempty"`
	LoyaltyProgramsSupported *bool                  `json:"loyaltyProgramsSupported,omitempty"`
	Pricing                  FlightOfferPricing     `json:"pricing"`
	Baggage                  FlightBaggage          `json:"baggage"`
	Fare                     FlightFare             `json:"fare"`
	Passengers               FlightSearchParameters `json:"passengers"`
	Seats                    *FlightSeats           `json:"seats,omitempty"`
	Segments                 []FlightSegment        `json:"segments"`
	SegmentFares             []FlightSegmentFare    `json:"segmentFares,omitempty"`
	Terms                    FlightTerms            `json:"terms"`
}

// FlightExternalOfferPrice is the unverified comparison price for an external seller.
type FlightExternalOfferPrice struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

// FlightExternalOfferBag describes carry-on or checked bag rules for an external seller.
type FlightExternalOfferBag struct {
	Included bool     `json:"included"`
	Quantity int      `json:"quantity,omitempty"`
	Price    *float64 `json:"price,omitempty"`
	PriceMax *float64 `json:"priceMax,omitempty"`
	WeightKg *float64 `json:"weightKg,omitempty"`
}

// FlightExternalOfferBaggage describes baggage details reported by an external seller.
type FlightExternalOfferBaggage struct {
	CarryOn *FlightExternalOfferBag `json:"carryOn,omitempty"`
	Checked *FlightExternalOfferBag `json:"checked,omitempty"`
	Notes   []string                `json:"notes,omitempty"`
}

// FlightExternalOffer represents a market price comparison link returned when includeExternalOffers is true.
type FlightExternalOffer struct {
	URL          string                      `json:"url"`
	PostData     string                      `json:"postData,omitempty"`
	ProviderName string                      `json:"providerName"`
	Price        FlightExternalOfferPrice    `json:"price"`
	Type         string                      `json:"type"`
	Conditions   map[string]any              `json:"conditions,omitempty"`
	FareName     *string                     `json:"fareName,omitempty"`
	Baggage      *FlightExternalOfferBaggage `json:"baggage,omitempty"`
}

// VerifyOfferResultSet holds a single verified offer result.
type VerifyOfferResultSet struct {
	Journey        FlightVerifyJourney   `json:"journey"`
	Changes        *FlightVerifyChanges  `json:"changes,omitempty"`
	SearchID       string                `json:"searchId,omitempty"`
	SessionID      string                `json:"sessionId,omitempty"`
	ExternalOffers []FlightExternalOffer `json:"externalOffers,omitempty"`
}

// VerifyOfferResponse is the response envelope for POST /flights/verify.
type VerifyOfferResponse struct {
	Data []VerifyOfferResultSet `json:"data"`
}

// VerifyOffer confirms that an offerId from SearchRates is still available and returns updated pricing and terms.
func (c *Client) VerifyOffer(ctx context.Context, req *VerifyOfferRequest) (*VerifyOfferResponse, error) {
	if req == nil || strings.TrimSpace(req.OfferID) == "" {
		return nil, errors.New("nuitee: offerId is required")
	}
	var resp VerifyOfferResponse
	if err := c.doJSON(ctx, http.MethodPost, flightsVerifyPath, nil, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
