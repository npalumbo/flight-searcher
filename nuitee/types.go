package nuitee

// CabinClass specifies the travel cabin for a search or filter.
type CabinClass string

const (
	CabinEconomy        CabinClass = "ECONOMY"
	CabinPremiumEconomy CabinClass = "PREMIUM_ECONOMY"
	CabinBusiness       CabinClass = "BUSINESS"
	CabinFirst          CabinClass = "FIRST"
)

// Direction indicates outbound or inbound leg direction.
type Direction string

const (
	DirectionOutbound Direction = "OUTBOUND"
	DirectionInbound  Direction = "INBOUND"
)

// SortBy specifies the field used to sort flight search results.
type SortBy string

const (
	SortByPrice     SortBy = "price"
	SortByDuration  SortBy = "duration"
	SortByDeparture SortBy = "departure"
	SortByArrival   SortBy = "arrival"
	SortByStops     SortBy = "stops"
)

// SortOrder specifies ascending or descending sort order.
type SortOrder string

const (
	SortOrderAsc  SortOrder = "asc"
	SortOrderDesc SortOrder = "desc"
)

// Margin configures optional per-request markup percentage overrides.
// Only honoured when flight margin editing is enabled on the account.
type Margin struct {
	RateSearch *float64 `json:"rateSearch,omitempty"`
	Seats      *float64 `json:"seats,omitempty"`
	Bags       *float64 `json:"bags,omitempty"`
	Penalties  *float64 `json:"penalties,omitempty"`
}

// FlightDuration expresses a duration in ISO 8601 format and minutes.
type FlightDuration struct {
	ISO8601 string `json:"iso8601"`
	Minutes int    `json:"minutes"`
}

// FlightLegDuration describes total elapsed time for one direction of a journey.
type FlightLegDuration struct {
	DayChange       int            `json:"dayChange"`
	Direction       Direction      `json:"direction"`
	Duration        FlightDuration `json:"duration"`
	OvernightFlight bool           `json:"overnightFlight"`
}

// FlightMoneyAmount represents a monetary amount with its ISO 4217 currency code.
type FlightMoneyAmount struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

// FlightItemPricing represents customer-facing pricing for an ancillary or fee item.
type FlightItemPricing struct {
	Display   FlightMoneyAmount `json:"display"`
	Converted bool              `json:"converted"`
}

// FlightPlatformFees breaks down LiteAPI platform fees included in total/fees when passed to the customer.
type FlightPlatformFees struct {
	MerchantOfRecord float64 `json:"merchantOfRecord,omitempty"`
	Ticketing        float64 `json:"ticketing,omitempty"`
	Ancillary        float64 `json:"ancillary,omitempty"`
	Total            float64 `json:"total,omitempty"`
}

// FlightPassengerPrice breaks down fare pricing for a single passenger type.
type FlightPassengerPrice struct {
	Base     float64 `json:"base"`
	Currency string  `json:"currency"`
	Fees     float64 `json:"fees"`
	Taxes    float64 `json:"taxes"`
	Total    float64 `json:"total"`
}

// FlightPerPassengerPrice holds per-passenger-type pricing breakdowns.
type FlightPerPassengerPrice struct {
	Adult  *FlightPassengerPrice `json:"adult,omitempty"`
	Child  *FlightPassengerPrice `json:"child,omitempty"`
	Infant *FlightPassengerPrice `json:"infant,omitempty"`
}

// FlightPrice is the full price breakdown including supplier base/taxes/fees and customer selling total.
type FlightPrice struct {
	Base         float64                  `json:"base"`
	Currency     string                   `json:"currency"`
	Fees         float64                  `json:"fees"`
	Taxes        float64                  `json:"taxes"`
	Total        float64                  `json:"total"`
	PlatformFees *FlightPlatformFees      `json:"platformFees,omitempty"`
	PerPassenger *FlightPerPassengerPrice `json:"perPassenger,omitempty"`
}

// FlightOfferPricing holds customer-facing pricing for an offer.
type FlightOfferPricing struct {
	Display   FlightPrice `json:"display"`
	Converted bool        `json:"converted"`
}

// FlightCarrier identifies the marketing and operating airlines for a segment.
type FlightCarrier struct {
	MarketingCode string `json:"marketingCode"`
	MarketingLogo string `json:"marketingLogo,omitempty"`
	MarketingName string `json:"marketingName,omitempty"`
	OperatingCode string `json:"operatingCode,omitempty"`
	OperatingLogo string `json:"operatingLogo,omitempty"`
	OperatingName string `json:"operatingName,omitempty"`
}

// FlightNumber holds marketing and operating flight numbers.
type FlightNumber struct {
	MarketingNumber string `json:"marketingNumber"`
	OperatingNumber string `json:"operatingNumber,omitempty"`
}

// FlightSegmentStop describes an en-route technical stop within a single segment.
type FlightSegmentStop struct {
	AirportCode   string         `json:"airportCode"`
	AirportName   string         `json:"airportName,omitempty"`
	ArrivalTime   string         `json:"arrivalTime"`
	DepartureTime string         `json:"departureTime"`
	Duration      FlightDuration `json:"duration"`
}

// FlightScheduleChange describes an airline substitution on a booked segment.
type FlightScheduleChange struct {
	PreviousCarrier       string `json:"previousCarrier,omitempty"`
	PreviousFlightNumber  string `json:"previousFlightNumber,omitempty"`
	PreviousDepartureTime string `json:"previousDepartureTime,omitempty"`
	PreviousArrivalTime   string `json:"previousArrivalTime,omitempty"`
	SyncedAt              string `json:"syncedAt,omitempty"`
}

// FlightSegment represents a single flight segment within a journey.
type FlightSegment struct {
	SegmentKey           string                `json:"segmentKey"`
	OriginCode           string                `json:"originCode"`
	OriginName           string                `json:"originName,omitempty"`
	DestinationCode      string                `json:"destinationCode"`
	DestinationName      string                `json:"destinationName,omitempty"`
	DepartureAirportName string                `json:"departureAirportName,omitempty"`
	ArrivalAirportName   string                `json:"arrivalAirportName,omitempty"`
	DepartureTime        string                `json:"departureTime"`
	ArrivalTime          string                `json:"arrivalTime"`
	Direction            Direction             `json:"direction,omitempty"`
	Duration             FlightDuration        `json:"duration"`
	Flight               FlightNumber          `json:"flight"`
	Carrier              FlightCarrier         `json:"carrier"`
	StopCount            int                   `json:"stopCount"`
	Stops                []FlightSegmentStop   `json:"stops,omitempty"`
	ScheduleChange       *FlightScheduleChange `json:"scheduleChange,omitempty"`
}

// FlightConnection describes a layover between two consecutive segments.
type FlightConnection struct {
	ArrivalAirportCode   string         `json:"arrivalAirportCode"`
	ArrivalAirportName   string         `json:"arrivalAirportName,omitempty"`
	ArrivalTime          string         `json:"arrivalTime"`
	ChangeAirport        bool           `json:"changeAirport"`
	DepartureAirportCode string         `json:"departureAirportCode"`
	DepartureAirportName string         `json:"departureAirportName,omitempty"`
	DepartureTime        string         `json:"departureTime"`
	Direction            Direction      `json:"direction"`
	Duration             FlightDuration `json:"duration"`
	Overnight            bool           `json:"overnight"`
}

// FlightFareFeatureSegment describes a fare feature status for a specific segment.
type FlightFareFeatureSegment struct {
	SegmentKey string `json:"segmentKey"`
	Status     string `json:"status"`
	Name       string `json:"name,omitempty"`
}

// FlightFareFeature describes a perk included or available with a fare brand.
type FlightFareFeature struct {
	Type        string                     `json:"type"`
	Status      string                     `json:"status"`
	Description string                     `json:"description,omitempty"`
	Segments    []FlightFareFeatureSegment `json:"segments,omitempty"`
}

// FlightFare summarizes fare family and availability attributes.
type FlightFare struct {
	Family          string              `json:"family,omitempty"`
	MixedCabin      bool                `json:"mixedCabin"`
	MixedFareFamily bool                `json:"mixedFareFamily"`
	SeatsRemaining  int                 `json:"seatsRemaining,omitempty"`
	Features        []FlightFareFeature `json:"features,omitempty"`
}

// FlightFee represents a change or refund penalty published by a provider.
type FlightFee struct {
	Pricing       *FlightItemPricing `json:"pricing,omitempty"`
	Percent       *float64           `json:"percent,omitempty"`
	Applicability string             `json:"applicability,omitempty"`
	Label         string             `json:"label,omitempty"`
}

// FlightTermsSummary is a human-readable policy message with severity.
type FlightTermsSummary struct {
	Level   string `json:"level"`
	Message string `json:"message"`
}

// FlightTerms contains booking change/refund conditions for an offer.
type FlightTerms struct {
	Changeable   bool                 `json:"changeable"`
	Refundable   bool                 `json:"refundable"`
	Summary      []FlightTermsSummary `json:"summary,omitempty"`
	ChangeFee    *FlightFee           `json:"changeFee,omitempty"`
	RefundFee    *FlightFee           `json:"refundFee,omitempty"`
	HasChangeFee bool                 `json:"hasChangeFee,omitempty"`
	HasRefundFee bool                 `json:"hasRefundFee,omitempty"`
}

// FlightBaggageItem describes an included or paid baggage allowance option.
type FlightBaggageItem struct {
	BagType       string             `json:"bagType"`
	Description   string             `json:"description,omitempty"`
	PassengerType string             `json:"passengerType"`
	Pieces        *int               `json:"pieces,omitempty"`
	Pricing       *FlightItemPricing `json:"pricing,omitempty"`
	Size          string             `json:"size,omitempty"`
	Unit          string             `json:"unit,omitempty"`
	WeightKg      *float64           `json:"weightKg,omitempty"`
}

// FlightBaggage summarizes included and purchasable baggage for an offer.
type FlightBaggage struct {
	HasCarryOnBag bool                `json:"hasCarryOnBag"`
	HasCheckedBag bool                `json:"hasCheckedBag"`
	Included      []FlightBaggageItem `json:"included,omitempty"`
	Paid          []FlightBaggageItem `json:"paid,omitempty"`
}

// FlightSegmentFare holds per-segment fare class and RBD details.
type FlightSegmentFare struct {
	SegmentKey     string `json:"segmentKey"`
	BookingCode    string `json:"bookingCode,omitempty"`
	Cabin          string `json:"cabin,omitempty"`
	FareBasisCode  string `json:"fareBasisCode,omitempty"`
	FareFamily     string `json:"fareFamily,omitempty"`
	SeatsRemaining int    `json:"seatsRemaining,omitempty"`
}

// FlightAmenity describes a single in-flight amenity for a segment.
type FlightAmenity struct {
	Available  bool    `json:"available"`
	Category   string  `json:"category"`
	Chargeable *bool   `json:"chargeable,omitempty"`
	Details    *string `json:"details,omitempty"`
	Name       string  `json:"name"`
}

// FlightSegmentAmenities links aircraft and in-flight amenities to a segment.
type FlightSegmentAmenities struct {
	SegmentKey   string          `json:"segmentKey"`
	AircraftType string          `json:"aircraftType,omitempty"`
	Amenities    []FlightAmenity `json:"amenities,omitempty"`
}

// FlightOfferProvider identifies the upstream provider when included on an offer.
type FlightOfferProvider struct {
	Code string `json:"code,omitempty"`
	Logo string `json:"logo,omitempty"`
}

// FlightOffer is a bookable offer returned in a flight search result.
type FlightOffer struct {
	OfferID                  string                   `json:"offerId"`
	SearchID                 string                   `json:"searchId,omitempty"`
	Expiration               string                   `json:"expiration,omitempty"`
	Pricing                  FlightOfferPricing       `json:"pricing"`
	Provider                 *FlightOfferProvider     `json:"provider,omitempty"`
	Fare                     FlightFare               `json:"fare"`
	Terms                    FlightTerms              `json:"terms"`
	LoyaltyProgramsSupported *bool                    `json:"loyaltyProgramsSupported,omitempty"`
	Baggage                  FlightBaggage            `json:"baggage"`
	Seats                    *FlightSeats             `json:"seats,omitempty"`
	SegmentFares             []FlightSegmentFare      `json:"segmentFares,omitempty"`
	SegmentAmenities         []FlightSegmentAmenities `json:"segmentAmenities,omitempty"`
}

// FlightSearchParameters echoes the passenger composition used in the search.
type FlightSearchParameters struct {
	Adults   int `json:"adults"`
	Children int `json:"children"`
	Infants  int `json:"infants"`
}

// FlightJourney represents a complete flight itinerary with its available offers.
type FlightJourney struct {
	JourneyKey    string                 `json:"journeyKey"`
	IsCheapest    bool                   `json:"isCheapest"`
	CheapestOffer *FlightOffer           `json:"cheapestOffer,omitempty"`
	Offers        []FlightOffer          `json:"offers"`
	Segments      []FlightSegment        `json:"segments"`
	Parameters    FlightSearchParameters `json:"parameters"`
	Timestamp     string                 `json:"timestamp,omitempty"`
	LegDurations  []FlightLegDuration    `json:"legDurations,omitempty"`
	TotalDuration *FlightDuration        `json:"totalDuration,omitempty"`
	Connections   []FlightConnection     `json:"connections,omitempty"`
}

// FlightSortOptionMeta points to the winning journey/offer for a sort criterion.
type FlightSortOptionMeta struct {
	JourneyKey *string  `json:"journeyKey,omitempty"`
	OfferID    *string  `json:"offerId,omitempty"`
	Price      *float64 `json:"price,omitempty"`
	Currency   string   `json:"currency,omitempty"`
}

// FlightSortMetadata provides precomputed winners across sort tabs.
type FlightSortMetadata struct {
	Best     *FlightSortOptionMeta `json:"best,omitempty"`
	Duration *FlightSortOptionMeta `json:"duration,omitempty"`
	Price    *FlightSortOptionMeta `json:"price,omitempty"`
	Stops    *FlightSortOptionMeta `json:"stops,omitempty"`
}
