// Md Raihan Islam Siyam - CSC 372 Part 3
// The types, validation and basic operations for the travel planner.
package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Category string

const (
	Flight    Category = "Flight"
	Hotel     Category = "Hotel"
	Transport Category = "Transportation"
	Activity  Category = "Activity"
)

var categories = []Category{Flight, Hotel, Transport, Activity}

const (
	Planned          = "Planned"
	Confirmed        = "Confirmed"
	Cancelled        = "Cancelled"
	dateLayout       = "2006-01-02"
	timeLayout       = "2006-01-02 15:04"
	maxMoney   int64 = 10000000000 // $100 million, keeps calculations safe
)

// All prices use cents instead of floating point dollars.
type Booking struct {
	ID        int      `json:"id"`
	Category  Category `json:"category"`
	Name      string   `json:"name"`
	Provider  string   `json:"provider"`
	From      string   `json:"from"`
	To        string   `json:"to"`
	Start     string   `json:"start"`
	End       string   `json:"end"`
	UnitCents int64    `json:"unit_cents"`
	Quantity  int      `json:"quantity"`
	Detail    string   `json:"detail"`
	Status    string   `json:"status"`
	Reference string   `json:"reference,omitempty"`
}

type Trip struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Origin      string    `json:"origin"`
	Country     string    `json:"country"`
	Destination string    `json:"destination"`
	Purpose     string    `json:"purpose"`
	Notes       string    `json:"notes"`
	StartDate   string    `json:"start_date"`
	EndDate     string    `json:"end_date"`
	Travelers   int       `json:"travelers"`
	BudgetCents int64     `json:"budget_cents"`
	Bookings    []Booking `json:"bookings"`
}

type Planner struct {
	Version       int    `json:"version"`
	NextTripID    int    `json:"next_trip_id"`
	NextBookingID int    `json:"next_booking_id"`
	Trips         []Trip `json:"trips"`
}

func newPlanner() Planner {
	return Planner{Version: 2, NextTripID: 1, NextBookingID: 1, Trips: []Trip{}}
}

func money(cents int64) string {
	if cents < 0 {
		return "-" + money(-cents)
	}
	return fmt.Sprintf("$%d.%02d", cents/100, cents%100)
}

func parseMoney(text string) (int64, error) {
	text = strings.TrimSpace(text)
	parts := strings.Split(text, ".")
	if len(parts) > 2 || len(parts[0]) == 0 {
		return 0, fmt.Errorf("enter a dollar amount such as 120.50")
	}
	for _, part := range parts {
		for _, char := range part {
			if char < '0' || char > '9' {
				return 0, fmt.Errorf("enter a non-negative dollar amount")
			}
		}
	}
	dollars, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || dollars > maxMoney/100 {
		return 0, fmt.Errorf("amount is too large")
	}
	cents := dollars * 100
	if len(parts) == 2 {
		if len(parts[1]) < 1 || len(parts[1]) > 2 {
			return 0, fmt.Errorf("use one or two decimal digits")
		}
		decimal, _ := strconv.ParseInt(parts[1], 10, 64)
		if len(parts[1]) == 1 {
			decimal *= 10
		}
		cents += decimal
	}
	if cents > maxMoney {
		return 0, fmt.Errorf("amount is too large")
	}
	return cents, nil
}

func parseDate(s string) (time.Time, error) {
	date, err := time.Parse(dateLayout, s)
	if err != nil || date.Format(dateLayout) != s || date.Year() < 1900 || date.Year() > 9998 {
		return time.Time{}, fmt.Errorf("use YYYY-MM-DD")
	}
	return date, nil
}
func parseTime(s string) (time.Time, error) {
	date, err := time.Parse(timeLayout, s)
	if err != nil || date.Format(timeLayout) != s {
		return time.Time{}, fmt.Errorf("use YYYY-MM-DD HH:MM (24-hour)")
	}
	return date, nil
}
func addDays(date string, days int) string {
	parsed, _ := parseDate(date)
	return parsed.AddDate(0, 0, days).Format(dateLayout)
}
func daysBetween(start string, end string) int {
	a, err1 := parseDate(start)
	b, err2 := parseDate(end)
	if err1 != nil || err2 != nil {
		return 0
	}
	return int(b.Sub(a).Hours() / 24)
}

func (t Trip) validate() error {
	if strings.TrimSpace(t.Name) == "" || strings.TrimSpace(t.Origin) == "" || strings.TrimSpace(t.Country) == "" || strings.TrimSpace(t.Destination) == "" {
		return fmt.Errorf("name, origin, country and destinations are required")
	}
	start, err1 := parseDate(t.StartDate)
	end, err2 := parseDate(t.EndDate)
	if err1 != nil || err2 != nil || end.Before(start) {
		return fmt.Errorf("invalid trip dates")
	}
	if end.After(start.AddDate(0, 0, 90)) {
		return fmt.Errorf("trip can be at most 91 calendar days")
	}
	if t.Travelers < 1 || t.Travelers > 20 {
		return fmt.Errorf("travelers must be between 1 and 20")
	}
	if t.BudgetCents < 0 || t.BudgetCents > maxMoney {
		return fmt.Errorf("invalid budget")
	}
	return nil
}

func (p *Planner) addTrip(t Trip) (int, error) {
	if err := t.validate(); err != nil {
		return 0, err
	}
	t.ID = p.NextTripID
	p.NextTripID++
	t.Bookings = []Booking{}
	p.Trips = append(p.Trips, t)
	return t.ID, nil
}
func (p *Planner) findTrip(id int) *Trip {
	for i := range p.Trips {
		if p.Trips[i].ID == id {
			return &p.Trips[i]
		}
	}
	return nil
}
func (t *Trip) findBooking(id int) *Booking {
	for i := range t.Bookings {
		if t.Bookings[i].ID == id {
			return &t.Bookings[i]
		}
	}
	return nil
}

func (b Booking) nights() int {
	if b.Category != Hotel || len(b.Start) < 10 || len(b.End) < 10 {
		return 0
	}
	return daysBetween(b.Start[:10], b.End[:10])
}
func (b Booking) total() int64 {
	units := 1
	if b.Category == Hotel {
		units = b.nights()
	}
	return b.UnitCents * int64(b.Quantity) * int64(units)
}
func (b Booking) priceLabel() string {
	switch b.Category {
	case Hotel:
		return fmt.Sprintf("%d room(s) x %d night(s) x %s", b.Quantity, b.nights(), money(b.UnitCents))
	case Transport:
		return fmt.Sprintf("%d paid unit(s) x %s", b.Quantity, money(b.UnitCents))
	default:
		return fmt.Sprintf("%d ticket(s) x %s", b.Quantity, money(b.UnitCents))
	}
}
func (b Booking) location() string {
	if b.To != "" && b.To != b.From {
		return b.From + " -> " + b.To
	}
	return b.From
}

func (t Trip) validateBooking(b Booking) error {
	valid := false
	for _, c := range categories {
		if c == b.Category {
			valid = true
		}
	}
	if !valid {
		return fmt.Errorf("unknown booking category")
	}
	if strings.TrimSpace(b.Name) == "" || strings.TrimSpace(b.Provider) == "" || strings.TrimSpace(b.From) == "" {
		return fmt.Errorf("name, provider and location are required")
	}
	if (b.Category == Flight || b.Category == Transport) && strings.TrimSpace(b.To) == "" {
		return fmt.Errorf("a destination is required for flights and transportation")
	}
	start, err1 := parseTime(b.Start)
	end, err2 := parseTime(b.End)
	if err1 != nil || err2 != nil || !end.After(start) {
		return fmt.Errorf("end must be later than start; use YYYY-MM-DD HH:MM")
	}
	first, _ := parseDate(t.StartDate)
	last, _ := parseDate(t.EndDate)
	if start.Before(first) || !end.Before(last.AddDate(0, 0, 1)) {
		return fmt.Errorf("booking must be within the trip's dates")
	}
	if (b.Category == Flight || b.Category == Activity) && b.Quantity > t.Travelers {
		return fmt.Errorf("participant count cannot exceed trip travelers")
	}
	if b.Category == Hotel && b.nights() < 1 {
		return fmt.Errorf("hotel stay must have at least one night")
	}
	if b.UnitCents < 0 || b.UnitCents > maxMoney || b.Quantity < 1 || b.Quantity > 100 || b.total() > maxMoney {
		return fmt.Errorf("invalid quantity or price")
	}
	if b.Status != Planned && b.Status != Confirmed && b.Status != Cancelled {
		return fmt.Errorf("invalid status")
	}
	return nil
}

func (p *Planner) addBooking(tripID int, b Booking) (int, error) {
	t := p.findTrip(tripID)
	if t == nil {
		return 0, fmt.Errorf("trip not found")
	}
	b.ID = p.NextBookingID
	if b.Status == "" {
		b.Status = Planned
	}
	if err := t.validateBooking(b); err != nil {
		return 0, err
	}
	p.NextBookingID++
	t.Bookings = append(t.Bookings, b)
	return b.ID, nil
}
func (p *Planner) changeStatus(tripID int, bookingID int, status string, reference string) error {
	t := p.findTrip(tripID)
	if t == nil {
		return fmt.Errorf("trip not found")
	}
	b := t.findBooking(bookingID)
	if b == nil {
		return fmt.Errorf("booking not found")
	}
	if b.Status == Cancelled {
		return fmt.Errorf("cancelled bookings cannot be changed")
	}
	if status == Confirmed && b.Status == Planned {
		b.Status = Confirmed
		b.Reference = strings.TrimSpace(reference)
		return nil
	}
	if status == Cancelled {
		b.Status = Cancelled
		return nil
	}
	return fmt.Errorf("invalid status change")
}
func (t Trip) sortedBookings() []Booking {
	result := append([]Booking{}, t.Bookings...)
	sort.Slice(result, func(i, j int) bool {
		if result[i].Start == result[j].Start {
			return result[i].ID < result[j].ID
		}
		return result[i].Start < result[j].Start
	})
	return result
}
func (t Trip) search(query string) []Booking {
	result := []Booking{}
	query = strings.ToLower(strings.TrimSpace(query))
	for _, b := range t.sortedBookings() {
		text := fmt.Sprintf("%s %s %s %s %s %s %s %s %s %s", b.Category, b.Name, b.Provider, b.From, b.To, b.Detail, b.Status, b.Reference, b.Start, b.End)
		if strings.Contains(strings.ToLower(text), query) {
			result = append(result, b)
		}
	}
	return result
}
