package parser

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"flight-aggregator/models"
	"fmt"
)

// FlightsWrapper is used for XML parsing when flights are wrapped in a root element.
type FlightsWrapper struct {
	XMLName xml.Name        `xml:"flights"`
	Flights []models.Flight `xml:"flight"`
}

// ParseFlights parses flight data from either JSON or XML format.
// It auto-detects the format based on the content.
func ParseFlights(data []byte) ([]models.Flight, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("empty response data")
	}

	// Trim whitespace for accurate detection
	trimmed := bytes.TrimSpace(data)

	// Auto-detect format
	if len(trimmed) > 0 && trimmed[0] == '<' {
		return parseXML(trimmed)
	}
	return parseJSON(trimmed)
}

// parseJSON handles JSON format parsing.
func parseJSON(data []byte) ([]models.Flight, error) {
	var flights []models.Flight
	if err := json.Unmarshal(data, &flights); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}
	return flights, nil
}

// parseXML handles XML format parsing.
// It tries multiple XML structures to handle different airline formats.
func parseXML(data []byte) ([]models.Flight, error) {
	// First try: wrapped in <flights> element
	var wrapper FlightsWrapper
	if err := xml.Unmarshal(data, &wrapper); err == nil && len(wrapper.Flights) > 0 {
		return wrapper.Flights, nil
	}

	// Second try: direct array of flight elements
	// This handles cases where XML has multiple <flight> elements at root
	decoder := xml.NewDecoder(bytes.NewReader(data))
	var flights []models.Flight

	for {
		token, err := decoder.Token()
		if err != nil {
			break
		}

		if se, ok := token.(xml.StartElement); ok {
			if se.Name.Local == "flight" {
				var flight models.Flight
				if err := decoder.DecodeElement(&flight, &se); err != nil {
					return nil, fmt.Errorf("failed to parse flight element: %w", err)
				}
				flights = append(flights, flight)
			}
		}
	}

	if len(flights) > 0 {
		return flights, nil
	}

	return nil, fmt.Errorf("failed to parse XML: no valid flight data found")
}
