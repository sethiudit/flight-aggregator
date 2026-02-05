package providers

import (
	"context"
	"encoding/json"
	"flight-aggregator/constants"
	"flight-aggregator/models"
	"flight-aggregator/parser"
	"math/rand"
	"time"
)

type Indigo struct {
	baseDelay time.Duration
}

func NewIndigo() *Indigo {
	return &Indigo{baseDelay: constants.IndigoBaseDelay}
}

func (p *Indigo) Name() string { return constants.AirlineIndigo }

func (p *Indigo) Search(ctx context.Context, req models.SearchRequest) ([]models.Flight, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	delay := p.baseDelay + time.Duration(rand.Intn(constants.IndigoRandomDelayMax))*time.Millisecond
	time.Sleep(delay)
	date, _ := time.Parse(constants.DateFormat, req.Date)

	// Indigo returns JSON format - simulate parsing JSON response
	flights := []models.Flight{
		{ID: "6E-1", Airline: constants.AirlineIndigo, FlightNumber: "6E-201", Origin: req.Origin, Destination: req.Destination,
			DepartureTime: date.Add(6*time.Hour + 15*time.Minute), ArrivalTime: date.Add(8*time.Hour + 10*time.Minute),
			Price: 4200, Currency: constants.DefaultCurrency, SeatsLeft: 5},
		{ID: "6E-2", Airline: constants.AirlineIndigo, FlightNumber: "6E-305", Origin: req.Origin, Destination: req.Destination,
			DepartureTime: date.Add(14 * time.Hour), ArrivalTime: date.Add(15*time.Hour + 55*time.Minute),
			Price: 3800, Currency: constants.DefaultCurrency, SeatsLeft: 12},
	}

	// Simulate JSON response format
	jsonData, err := json.Marshal(flights)
	if err != nil {
		return nil, err
	}

	// Parse the response (auto-detects JSON/XML format)
	return parser.ParseFlights(jsonData)
}

var _ Provider = (*Indigo)(nil)
