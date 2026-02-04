package providers

import (
	"context"
	"flight-aggregator/constants"
	"flight-aggregator/models"
	"math/rand"
	"time"
)

type SpiceJet struct {
	baseDelay time.Duration
}

func NewSpiceJet() *SpiceJet {
	return &SpiceJet{baseDelay: constants.SpiceJetBaseDelay}
}

func (p *SpiceJet) Name() string { return constants.AirlineSpiceJet }

func (p *SpiceJet) Search(ctx context.Context, req models.SearchRequest) ([]models.Flight, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	delay := p.baseDelay + time.Duration(rand.Intn(constants.SpiceJetRandomDelayMax))*time.Millisecond
	time.Sleep(delay)
	date, _ := time.Parse(constants.DateFormat, req.Date)
	return []models.Flight{
		{ID: "SG-1", Airline: constants.AirlineSpiceJet, FlightNumber: "SG-401", Origin: req.Origin, Destination: req.Destination,
			DepartureTime: date.Add(7*time.Hour + 45*time.Minute), ArrivalTime: date.Add(9*time.Hour + 35*time.Minute),
			Price: 3500, Currency: constants.DefaultCurrency, SeatsLeft: 15},
		{ID: "SG-2", Airline: constants.AirlineSpiceJet, FlightNumber: "SG-502", Origin: req.Origin, Destination: req.Destination,
			DepartureTime: date.Add(16 * time.Hour), ArrivalTime: date.Add(17*time.Hour + 50*time.Minute),
			Price: 4100, Currency: constants.DefaultCurrency, SeatsLeft: 7},
	}, nil
}

var _ Provider = (*SpiceJet)(nil)
