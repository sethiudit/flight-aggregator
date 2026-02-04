package main

import (
	"log"
	"net/http"

	"flight-aggregator/constants"
	"flight-aggregator/handlers"
	"flight-aggregator/providers"
	"flight-aggregator/service"
)

func main() {
	airlines := []providers.Provider{
		providers.NewIndigo(),
		providers.NewAirIndia(),
		providers.NewSpiceJet(),
		providers.NewVistara(),
		providers.NewAkasa(),
	}

	agg := service.NewAggregator(airlines, constants.DefaultAggregatorTimeout)
	searchHandler := handlers.NewSearchHandler(agg)

	http.Handle(constants.FlightSearchEndpoint, searchHandler)
	http.HandleFunc(constants.HealthEndpoint, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(constants.HealthOK))
	})

	log.Printf("Flight aggregator listening on %s", constants.ServerPort)
	log.Printf("Try: GET http://localhost%s%s?origin=DEL&destination=BOM&date=2025-02-10", constants.ServerPort, constants.FlightSearchEndpoint)
	if err := http.ListenAndServe(constants.ServerPort, nil); err != nil {
		log.Fatal(err)
	}
}
