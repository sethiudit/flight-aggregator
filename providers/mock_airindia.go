package providers

import (
	"context"
	"encoding/xml"
	"flight-aggregator/constants"
	"flight-aggregator/models"
	"flight-aggregator/parser"
	"math/rand"
	"time"
)

type AirIndia struct {
	baseDelay time.Duration
}

func NewAirIndia() *AirIndia {
	return &AirIndia{baseDelay: constants.AirIndiaBaseDelay}
}

func (p *AirIndia) Name() string { return constants.AirlineAirIndia }

func (p *AirIndia) Search(ctx context.Context, req models.SearchRequest) ([]models.Flight, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	delay := p.baseDelay + time.Duration(rand.Intn(constants.AirIndiaRandomDelayMax))*time.Millisecond
	time.Sleep(delay)
	date, _ := time.Parse(constants.DateFormat, req.Date)

	// Air India returns XML format - simulate parsing XML response
	flights := []models.Flight{
		{ID: "AI-1", Airline: constants.AirlineAirIndia, FlightNumber: "AI-101", Origin: req.Origin, Destination: req.Destination,
			DepartureTime: date.Add(9 * time.Hour), ArrivalTime: date.Add(11*time.Hour + 20*time.Minute),
			Price: 6500, Currency: constants.DefaultCurrency, SeatsLeft: 8},
		{ID: "AI-2", Airline: constants.AirlineAirIndia, FlightNumber: "AI-205", Origin: req.Origin, Destination: req.Destination,
			DepartureTime: date.Add(18*time.Hour + 30*time.Minute), ArrivalTime: date.Add(20*time.Hour + 50*time.Minute),
			Price: 5800, Currency: constants.DefaultCurrency, SeatsLeft: 3},
	}

	// Simulate XML response format
	xmlData, err := xml.MarshalIndent(parser.FlightsWrapper{Flights: flights}, "", "  ")
	if err != nil {
		return nil, err
	}

	// Parse the XML response (simulating real-world XML parsing)
	return parser.ParseFlights(xmlData)
}

var _ Provider = (*AirIndia)(nil)
