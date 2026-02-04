package models

import "time"

// Flight represents a single flight offer from an airline.
type Flight struct {
	ID            string    `json:"id"`
	Airline       string    `json:"airline"`
	FlightNumber  string    `json:"flight_number"`
	Origin        string    `json:"origin"`
	Destination   string    `json:"destination"`
	DepartureTime time.Time `json:"departure_time"`
	ArrivalTime   time.Time `json:"arrival_time"`
	Price         float64   `json:"price"`
	Currency      string    `json:"currency"`
	SeatsLeft     int       `json:"seats_left"`
}

// SearchRequest is the user's search criteria.
type SearchRequest struct {
	Origin      string `json:"origin"`
	Destination string `json:"destination"`
	Date        string `json:"date"`   // YYYY-MM-DD
	Limit       int    `json:"limit"`  // page size (default applied in handler)
	Offset      int    `json:"offset"` // skip N results
}

// SearchResponse is the aggregated result from all airlines.
type SearchResponse struct {
	Flights       []Flight `json:"flights"`
	Total         int      `json:"total"`
	Limit         int      `json:"limit"`
	Offset        int      `json:"offset"`
	SearchIn      string   `json:"search_in_ms,omitempty"`
	Sources       []string `json:"sources"`
	FailedSources []string `json:"failed_sources,omitempty"`
}
