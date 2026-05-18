package main

import "strings"

var destinations = []Destination{
	{
		ID:          1,
		Name:        "Phnom Penh",
		Country:     "Cambodia",
		Description: "Digital nomad hub with low cost of living",
		Tags:        []string{"cheap", "coworking", "foods"},
		CostPerDay:  35.0,
		IsRemote:    true,
	},
	{
		ID:          2,
		Name:        "Lisbon",
		Country:     "Portugal",
		Description: "European base with great weather and fast internet",
		Tags:        []string{"europe", "surf", "startup"},
		CostPerDay:  80.0,
		IsRemote:    true,
	},
	{
		ID:          3,
		Name:        "Medellín",
		Country:     "Colombia",
		Description: "Spring climate year-round, thriving tech scene",
		Tags:        []string{"latin-america", "coworking", "cheap"},
		CostPerDay:  45.0,
		IsRemote:    true,
	},
}

var nextID = 4

func getAllDestinations() []Destination {
	return destinations
}

func getDestinationByID(id int) (Destination, bool) {
	for _, d := range destinations {
		if d.ID == id {
			return d, true
		}
	}
	return Destination{}, false
}

func filterByCountry(country string) []Destination {
	result := []Destination{}
	country = strings.ToLower(country)
	for _, d := range destinations {
		if strings.ToLower(d.Country) == country {
			result = append(result, d)
		}
	}
	return result
}

func filterByMaxCost(max float64) []Destination {
	result := []Destination{}
	for _, d := range destinations {
		if d.CostPerDay <= max {
			result = append(result, d)
		}
	}
	return result
}

func createDestination(input CreateDestinationInput) Destination {
	d := Destination{
		ID:          nextID,
		Name:        input.Name,
		Country:     input.Country,
		Description: input.Description,
		Tags:        input.Tags,
		CostPerDay:  input.CostPerDay,
		IsRemote:    input.IsRemote,
	}
	destinations = append(destinations, d)
	nextID++
	return d
}

func updateDestination(id int, input CreateDestinationInput) (Destination, bool) {
	for i, d := range destinations {
		if d.ID == id {
			destinations[i].Name = input.Name
			destinations[i].Country = input.Country
			destinations[i].Description = input.Description
			destinations[i].Tags = input.Tags
			destinations[i].CostPerDay = input.CostPerDay
			destinations[i].IsRemote = input.IsRemote
			return destinations[i], true
		}
	}
	return Destination{}, false
}
