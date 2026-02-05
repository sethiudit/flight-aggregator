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

type Vistara struct {
	baseDelay time.Duration
}

func NewVistara() *Vistara {
	return &Vistara{baseDelay: constants.VistaraBaseDelay}
}

func (p *Vistara) Name() string { return constants.AirlineVistara }

func (p *Vistara) Search(ctx context.Context, req models.SearchRequest) ([]models.Flight, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	delay := p.baseDelay + time.Duration(rand.Intn(constants.VistaraRandomDelayMax))*time.Millisecond
	time.Sleep(delay)
	date, _ := time.Parse(constants.DateFormat, req.Date)

	// Vistara returns XML format - simulate parsing XML response
	flights := []models.Flight{
		{ID: "UK-1", Airline: constants.AirlineVistara, FlightNumber: "UK-801", Origin: req.Origin, Destination: req.Destination,
			DepartureTime: date.Add(10*time.Hour + 30*time.Minute), ArrivalTime: date.Add(12*time.Hour + 25*time.Minute),
			Price: 7200, Currency: constants.DefaultCurrency, SeatsLeft: 4},
		{ID: "UK-2", Airline: constants.AirlineVistara, FlightNumber: "UK-902", Origin: req.Origin, Destination: req.Destination,
			DepartureTime: date.Add(19 * time.Hour), ArrivalTime: date.Add(20*time.Hour + 55*time.Minute),
			Price: 6800, Currency: constants.DefaultCurrency, SeatsLeft: 9},
	}

	// Simulate XML response format
	xmlData, err := xml.MarshalIndent(parser.FlightsWrapper{Flights: flights}, "", "  ")
	if err != nil {
		return nil, err
	}

	// Parse the XML response (simulating real-world XML parsing)
	return parser.ParseFlights(xmlData)
}

var _ Provider = (*Vistara)(nil)
