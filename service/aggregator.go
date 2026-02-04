package service

import (
	"context"
	"flight-aggregator/constants"
	"flight-aggregator/models"
	"flight-aggregator/providers"
	"sort"
	"sync"
	"time"
)

// Aggregator calls all airline providers concurrently and merges results.
type Aggregator struct {
	providers []providers.Provider
	timeout   time.Duration
}

func NewAggregator(providers []providers.Provider, timeout time.Duration) *Aggregator {
	if timeout == 0 {
		timeout = constants.FallbackTimeout
	}
	return &Aggregator{providers: providers, timeout: timeout}
}

// providerResult holds the result from a single provider search.
type providerResult struct {
	flights []models.Flight
	source  string
	err     error
}

// Search runs search across all providers in parallel and returns combined results.
// Uses graceful degradation - returns partial results if some providers fail.
func (a *Aggregator) Search(ctx context.Context, req models.SearchRequest) (models.SearchResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, a.timeout)
	defer cancel()

	start := time.Now()

	// Channel-based collection - better for high concurrency than mutex
	resultCh := make(chan providerResult, len(a.providers))

	// Launch all providers concurrently
	var wg sync.WaitGroup
	for _, p := range a.providers {
		provider := p
		wg.Add(1)
		go func() {
			defer wg.Done()
			flights, err := provider.Search(ctx, req)
			resultCh <- providerResult{flights: flights, source: provider.Name(), err: err}
		}()
	}

	// Close channel when all goroutines complete
	go func() {
		wg.Wait()
		close(resultCh)
	}()

	// Collect results - don't fail on individual provider errors (graceful degradation)
	var allFlights []models.Flight
	var sources []string
	var failedSources []string

	for result := range resultCh {
		if result.err != nil {
			failedSources = append(failedSources, result.source)
			continue // Continue collecting other results
		}
		allFlights = append(allFlights, result.flights...)
		sources = append(sources, result.source)
	}

	// Only return error if ALL providers failed
	if len(allFlights) == 0 && len(failedSources) > 0 {
		return models.SearchResponse{}, constants.ErrAllProvidersFailed
	}

	total := len(allFlights)
	// Sort once: by price ascending, then by departure time
	sort.Slice(allFlights, func(i, j int) bool {
		if allFlights[i].Price != allFlights[j].Price {
			return allFlights[i].Price < allFlights[j].Price
		}
		return allFlights[i].DepartureTime.Before(allFlights[j].DepartureTime)
	})

	// Paginate: slice [offset : offset+limit]
	limit := req.Limit
	offset := req.Offset
	end := offset + limit

	// Boundary safety checks to prevent slice panics
	if offset < 0 {
		offset = 0
	}
	if offset > total {
		offset = total
	}
	if end > total {
		end = total
	}
	if end < offset {
		end = offset
	}
	paged := allFlights[offset:end]

	elapsed := time.Since(start)
	return models.SearchResponse{
		Flights:       paged,
		Total:         total,
		Limit:         limit,
		Offset:        offset,
		SearchIn:      elapsed.String(),
		Sources:       sources,
		FailedSources: failedSources,
	}, nil
}
