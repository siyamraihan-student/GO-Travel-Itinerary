// Md Raihan Islam Siyam - CSC 372 Part 3
// Simulated travel offers. Each provider uses the same interface.
package main

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

type Offer struct {
	Code    string
	Booking Booking
}

type Provider interface {
	offers(Trip) []Offer
}

type FlightProvider struct{}
type HotelProvider struct{}
type TransportProvider struct{}
type ActivityProvider struct{}

func (FlightProvider) offers(t Trip) []Offer {
	result := []Offer{}
	// These times and prices are invented, not actual airline schedules.
	for _, route := range []struct{ code, from, to, day, start, end string }{
		{"OUT", t.Origin, t.Destination, t.StartDate, "07:00", "10:00"},
		{"BACK", t.Destination, t.Origin, t.EndDate, "18:00", "21:00"},
	} {
		for _, option := range []struct {
			code, name, detail string
			price              int64
		}{
			{"1", "Skyline Demo Air", "Economy | 1 carry-on", 14900},
			{"2", "Horizon Demo Air", "Flex | checked bag included", 21900},
			{"3", "Cloud Demo Air", "Business | flexible ticket", 39900},
		} {
			result = append(result, Offer{route.code + option.code, Booking{Category: Flight, Name: option.name, Provider: option.name, From: route.from, To: route.to, Start: route.day + " " + route.start, End: route.day + " " + route.end, UnitCents: option.price, Quantity: t.Travelers, Detail: option.detail, Status: Planned}})
		}
	}
	return result
}
func (HotelProvider) offers(t Trip) []Offer {
	if t.StartDate == t.EndDate {
		return nil
	}
	result := []Offer{}
	for _, option := range []struct {
		code, name, detail string
		price              int64
	}{
		{"H1", "City Nest Demo Inn", "Standard double | Wi-Fi", 7900},
		{"H2", "Vista Demo Hotel", "Deluxe double | breakfast, gym", 12900},
		{"H3", "Grand Demo Suites", "Suite | pool, breakfast", 22900},
	} {
		b := Booking{Category: Hotel, Name: option.name, Provider: option.name, From: t.Destination, Start: t.StartDate + " 15:00", End: t.EndDate + " 11:00", UnitCents: option.price, Quantity: (t.Travelers + 1) / 2, Detail: option.detail, Status: Planned}
		result = append(result, Offer{option.code, b})
	}
	return result
}
func (TransportProvider) offers(t Trip) []Offer {
	result := []Offer{}
	for _, route := range []struct{ code, day, from, to, start, end string }{
		{"T", t.StartDate, t.Destination + " airport", t.Destination + " city center", "10:30", "11:15"},
		{"R", t.EndDate, t.Destination + " city center", t.Destination + " airport", "15:30", "16:15"},
	} {
		for _, option := range []struct {
			code, name, detail string
			price              int64
		}{
			{"1", "Demo Shuttle", "Shared transfer | up to 4 passengers per group", 1800},
			{"2", "Demo Taxi", "Private transfer | up to 4 passengers per vehicle", 3500},
			{"3", "Demo Executive Car", "Private premium transfer | up to 4 passengers", 6500},
		} {
			b := Booking{Category: Transport, Name: option.name, Provider: option.name, From: route.from, To: route.to, Start: route.day + " " + route.start, End: route.day + " " + route.end, UnitCents: option.price, Quantity: (t.Travelers + 3) / 4, Detail: option.detail, Status: Planned}
			result = append(result, Offer{route.code + option.code, b})
		}
	}
	return result
}
func (ActivityProvider) offers(t Trip) []Offer {
	day := t.StartDate
	if daysBetween(t.StartDate, t.EndDate) >= 2 {
		day = addDays(t.StartDate, 1)
	}
	result := []Offer{}
	for _, option := range []struct {
		code, name, start, end, detail string
		price                          int64
	}{
		{"A1", "City walking tour", "12:00", "13:30", "Guided sightseeing", 2500},
		{"A2", "Museum discovery", "14:00", "15:30", "Timed admission", 1800},
		{"A3", "Local food experience", "16:00", "17:00", "Food tasting", 4500},
		{"A4", "Sunset photography tour", "17:00", "18:00", "Outdoor group tour", 3000},
	} {
		b := Booking{Category: Activity, Name: option.name, Provider: "Demo Experiences", From: t.Destination, Start: day + " " + option.start, End: day + " " + option.end, UnitCents: option.price, Quantity: t.Travelers, Detail: option.detail, Status: Planned}
		result = append(result, Offer{option.code, b})
	}
	return result
}

// Four goroutines produce independent lists and send them through a channel.
// WaitGroup closes the channel only after every provider has finished.
func searchCatalog(t Trip) []Offer {
	// Demo offers use the first destination in a multi-city trip.
	t.Destination = strings.TrimSpace(strings.Split(t.Destination, ",")[0])
	providers := []Provider{FlightProvider{}, HotelProvider{}, TransportProvider{}, ActivityProvider{}}
	results := make(chan []Offer, len(providers))
	var wg sync.WaitGroup
	for _, provider := range providers {
		wg.Add(1)
		go func(p Provider) {
			defer wg.Done()
			results <- p.offers(t)
		}(provider)
	}
	go func() { wg.Wait(); close(results) }()
	offers := []Offer{}
	for group := range results {
		offers = append(offers, group...)
	}
	sort.Slice(offers, func(i, j int) bool {
		if offers[i].Booking.total() == offers[j].Booking.total() {
			return offers[i].Code < offers[j].Code
		}
		return offers[i].Booking.total() < offers[j].Booking.total()
	})
	return offers
}
func findOffer(offers []Offer, code string) (Offer, error) {
	for _, offer := range offers {
		if offer.Code == code {
			return offer, nil
		}
	}
	return Offer{}, fmt.Errorf("offer not found")
}
