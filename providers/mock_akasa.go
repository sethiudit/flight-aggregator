package providers

import (
	"context"
	"flight-aggregator/constants"
	"flight-aggregator/models"
	"math/rand"
	"time"
)

type Akasa struct {
	baseDelay time.Duration
}

func NewAkasa() *Akasa {
	return &Akasa{baseDelay: constants.AkasaBaseDelay}
}

func (p *Akasa) Name() string { return constants.AirlineAkasa }

func (p *Akasa) Search(ctx context.Context, req models.SearchRequest) ([]models.Flight, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	delay := p.baseDelay + time.Duration(rand.Intn(constants.AkasaRandomDelayMax))*time.Millisecond
	time.Sleep(delay)
	date, _ := time.Parse(constants.DateFormat, req.Date)
	return []models.Flight{
		{ID: "QP-1", Airline: constants.AirlineAkasa, FlightNumber: "QP-1101", Origin: req.Origin, Destination: req.Destination,
			DepartureTime: date.Add(11 * time.Hour), ArrivalTime: date.Add(12*time.Hour + 45*time.Minute),
			Price: 3900, Currency: constants.DefaultCurrency, SeatsLeft: 11},
		{ID: "QP-2", Airline: constants.AirlineAkasa, FlightNumber: "QP-1202", Origin: req.Origin, Destination: req.Destination,
			DepartureTime: date.Add(21 * time.Hour), ArrivalTime: date.Add(22*time.Hour + 45*time.Minute),
			Price: 3600, Currency: constants.DefaultCurrency, SeatsLeft: 6},
	}, nil
}

var _ Provider = (*Akasa)(nil)
