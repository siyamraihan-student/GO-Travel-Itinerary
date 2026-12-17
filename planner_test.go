package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sampleTrip() Trip {
	return Trip{Name: "California Trip", Origin: "Seattle, USA", Country: "USA", Destination: "San Francisco, San Jose", StartDate: "2027-01-10", EndDate: "2027-01-13", Travelers: 2, BudgetCents: 200000}
}
func sampleBooking(category Category) Booking {
	return Booking{Category: category, Name: "Demo booking", Provider: "Demo provider", From: "Seattle", To: "San Francisco", Start: "2027-01-10 09:00", End: "2027-01-10 11:00", UnitCents: 10000, Quantity: 2, Status: Planned}
}
func TestCreateAndValidateTrip(t *testing.T) {
	p := newPlanner()
	id, err := p.addTrip(sampleTrip())
	if err != nil || id != 1 || p.findTrip(id) == nil {
		t.Fatalf("create trip: %d %v", id, err)
	}
	invalid := sampleTrip()
	invalid.Country = ""
	if _, err := p.addTrip(invalid); err == nil {
		t.Fatal("missing country accepted")
	}
	invalid = sampleTrip()
	invalid.EndDate = "2027-01-09"
	if _, err := p.addTrip(invalid); err == nil {
		t.Fatal("reversed dates accepted")
	}
	invalid = sampleTrip()
	invalid.StartDate = "2027-02-30"
	if _, err := p.addTrip(invalid); err == nil {
		t.Fatal("impossible date accepted")
	}
	if p.NextTripID != 2 {
		t.Fatal("invalid trips changed IDs")
	}
}
func TestMoney(t *testing.T) {
	for input, want := range map[string]int64{"0": 0, "12.3": 1230, "19.99": 1999, "125": 12500} {
		got, err := parseMoney(input)
		if err != nil || got != want {
			t.Errorf("%q: got %d, %v", input, got, err)
		}
	}
	for _, input := range []string{"-1", "12.345", "NaN", "1e5", "1.", "99999999999999", ""} {
		if _, err := parseMoney(input); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
}
func TestFourBookingTypesAndBudget(t *testing.T) {
	p := newPlanner()
	id, _ := p.addTrip(sampleTrip())
	flight := sampleBooking(Flight)
	hotel := sampleBooking(Hotel)
	hotel.Start = "2027-01-10 15:00"
	hotel.End = "2027-01-13 11:00"
	hotel.UnitCents = 12550
	hotel.Quantity = 1
	transport := sampleBooking(Transport)
	transport.UnitCents = 4500
	transport.Quantity = 1
	activity := sampleBooking(Activity)
	activity.UnitCents = 2500
	for _, b := range []Booking{flight, hotel, transport, activity} {
		if _, err := p.addBooking(id, b); err != nil {
			t.Fatal(err)
		}
	}
	trip := p.findTrip(id)
	amounts, total, _ := trip.spending()
	if hotel.nights() != 3 || amounts[Hotel] != 37650 || total != 67150 {
		t.Fatalf("unexpected totals: %v %d", amounts, total)
	}
	if err := p.changeStatus(id, 1, Confirmed, "TEST-123"); err != nil {
		t.Fatal(err)
	}
	if err := p.changeStatus(id, 4, Cancelled, ""); err != nil {
		t.Fatal(err)
	}
	_, total, confirmed := trip.spending()
	if total != 62150 || confirmed != 20000 {
		t.Fatalf("cancel/confirm total: %d %d", total, confirmed)
	}
}
func TestBookingValidation(t *testing.T) {
	p := newPlanner()
	id, _ := p.addTrip(sampleTrip())
	b := sampleBooking(Flight)
	b.End = "2027-01-14 10:00"
	if _, err := p.addBooking(id, b); err == nil {
		t.Fatal("booking outside trip accepted")
	}
	b = sampleBooking(Flight)
	b.Quantity = 3
	if _, err := p.addBooking(id, b); err == nil {
		t.Fatal("too many passengers accepted")
	}
	b = sampleBooking(Hotel)
	if _, err := p.addBooking(id, b); err == nil {
		t.Fatal("zero-night hotel accepted")
	}
	b = sampleBooking(Activity)
	b.UnitCents = -1
	if _, err := p.addBooking(id, b); err == nil {
		t.Fatal("negative cost accepted")
	}
	if p.NextBookingID != 1 {
		t.Fatal("invalid booking changed ID")
	}
}
func TestSortingAndSearch(t *testing.T) {
	p := newPlanner()
	id, _ := p.addTrip(sampleTrip())
	late := sampleBooking(Activity)
	late.Name = "Museum Tour"
	late.Start = "2027-01-11 10:00"
	late.End = "2027-01-11 11:00"
	p.addBooking(id, late)
	p.addBooking(id, sampleBooking(Flight))
	trip := p.findTrip(id)
	if trip.sortedBookings()[0].Category != Flight {
		t.Fatal("not sorted")
	}
	if len(trip.search("MUSEUM")) != 1 {
		t.Fatal("case-insensitive search failed")
	}
}
func TestConflicts(t *testing.T) {
	p := newPlanner()
	id, _ := p.addTrip(sampleTrip())
	a := sampleBooking(Flight)
	p.addBooking(id, a)
	b := sampleBooking(Activity)
	b.Start = "2027-01-10 10:00"
	b.End = "2027-01-10 12:00"
	p.addBooking(id, b)
	hotel := sampleBooking(Hotel)
	hotel.Start = "2027-01-10 08:00"
	hotel.End = "2027-01-12 11:00"
	p.addBooking(id, hotel)
	rental := sampleBooking(Transport)
	rental.Name = "Rental car"
	rental.Start = "2027-01-10 08:00"
	rental.End = "2027-01-12 11:00"
	p.addBooking(id, rental)
	trip := p.findTrip(id)
	if len(trip.conflicts()) != 1 {
		t.Fatalf("expected only flight/activity conflict, got %d", len(trip.conflicts()))
	}
	p.changeStatus(id, 2, Cancelled, "")
	if len(trip.conflicts()) != 0 {
		t.Fatal("cancelled booking still caused conflict")
	}
}
func TestHotelItinerary(t *testing.T) {
	p := newPlanner()
	id, _ := p.addTrip(sampleTrip())
	b := sampleBooking(Hotel)
	b.Name = "Bay Hotel"
	b.Start = "2027-01-10 15:00"
	b.End = "2027-01-13 11:00"
	p.addBooking(id, b)
	var output bytes.Buffer
	printItinerary(&output, *p.findTrip(id))
	for _, text := range []string{"Hotel check-in", "Hotel check-out", "DAY 4", "Overnight: Bay Hotel", "BUDGET SUMMARY"} {
		if !strings.Contains(output.String(), text) {
			t.Errorf("missing %s", text)
		}
	}
	if strings.Count(output.String(), "Overnight: Bay Hotel") != 3 {
		t.Fatal("incorrect overnight stay count")
	}
}
func TestSaveAndReload(t *testing.T) {
	p := newPlanner()
	id, _ := p.addTrip(sampleTrip())
	p.addBooking(id, sampleBooking(Flight))
	path := filepath.Join(t.TempDir(), "trips.json")
	if err := savePlanner(path, p); err != nil {
		t.Fatal(err)
	}
	saved, err := loadPlanner(path)
	if err != nil {
		t.Fatal(err)
	}
	if saved.NextBookingID != 2 || saved.findTrip(id).Bookings[0].Category != Flight {
		t.Fatal("saved data lost")
	}
	os.WriteFile(path, []byte("broken json"), 0600)
	if _, err := loadPlanner(path); err == nil {
		t.Fatal("corrupt file accepted")
	}
}
func TestConcurrentDemoCatalog(t *testing.T) {
	trip := sampleTrip()
	offers := searchCatalog(trip)
	if len(offers) != 19 {
		t.Fatalf("expected 19 offers, got %d", len(offers))
	}
	seen := make(map[string]bool)
	for _, offer := range offers {
		if seen[offer.Code] {
			t.Fatal("duplicate offer code")
		}
		seen[offer.Code] = true
		if err := trip.validateBooking(offer.Booking); err != nil {
			t.Fatalf("invalid offer %s: %v", offer.Code, err)
		}
	}
	if _, err := findOffer(offers, "H2"); err != nil {
		t.Fatal(err)
	}
}
