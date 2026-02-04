package constants

import (
	"errors"
	"time"
)

// Server configuration
const (
	ServerPort = ":8080"
)

// API endpoints
const (
	FlightSearchEndpoint = "/api/flights/search"
	HealthEndpoint       = "/health"
)

// Timeout configuration
const (
	DefaultAggregatorTimeout = 8 * time.Second
	FallbackTimeout          = 10 * time.Second
)

// Pagination defaults
const (
	DefaultLimit  = 50
	MaxLimit      = 50
	DefaultOffset = 0
)

// Date format
const (
	DateFormat = "2006-01-02"
)

// Currency
const (
	DefaultCurrency = "INR"
)

// Provider base delays (simulated network latency)
const (
	IndigoBaseDelay   = 500 * time.Millisecond
	AirIndiaBaseDelay = 120 * time.Millisecond
	SpiceJetBaseDelay = 90 * time.Millisecond
	VistaraBaseDelay  = 100 * time.Millisecond
	AkasaBaseDelay    = 70 * time.Millisecond
)

// Provider random delay ranges
const (
	IndigoRandomDelayMax   = 100
	AirIndiaRandomDelayMax = 80
	SpiceJetRandomDelayMax = 70
	VistaraRandomDelayMax  = 90
	AkasaRandomDelayMax    = 60
)

// Airline names
const (
	AirlineIndigo   = "IndiGo"
	AirlineAirIndia = "Air India"
	AirlineSpiceJet = "SpiceJet"
	AirlineVistara  = "Vistara"
	AirlineAkasa    = "Akasa Air"
)

// Response messages
const (
	HealthOK           = "ok"
	MethodNotAllowed   = "method not allowed"
	MissingQueryParams = "missing query: origin, destination, date (YYYY-MM-DD)"
)

// Errors
var (
	ErrAllProvidersFailed = errors.New("all providers failed")
)

// Content types
const (
	ContentTypeJSON = "application/json"
)
