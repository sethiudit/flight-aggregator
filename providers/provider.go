package providers

import (
	"context"
	"flight-aggregator/models"
)

// Provider fetches flights from a single airline/source.
type Provider interface {
	Name() string
	Search(ctx context.Context, req models.SearchRequest) ([]models.Flight, error)
}
