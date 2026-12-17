// Md Raihan Islam Siyam
// CSC 372 - Part 3: Travel Itinerary Planner
// The terminal commands and user input are handled here.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Console struct {
	scanner  *bufio.Scanner
	planner  Planner
	path     string
	activeID int
	dirty    bool
}

func main() {
	path := "travel_trips.json"
	if len(os.Args) > 2 {
		fmt.Fprintln(os.Stderr, "Usage: go run . [data-file.json]")
		os.Exit(1)
	}
	if len(os.Args) == 2 {
		path = os.Args[1]
	}
	planner, err := loadPlanner(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Could not open saved trips:", err)
		os.Exit(1)
	}
	c := Console{scanner: bufio.NewScanner(os.Stdin), planner: planner, path: path}
	fmt.Println("============================================================")
	fmt.Println("                      JOURNEY PLANNER")
	fmt.Println("          Flights | Hotels | Transportation | Activities")
	fmt.Println("============================================================")
	fmt.Printf("%d saved trip(s). Type 'help' to see commands.\n", len(planner.Trips))
	fmt.Println("Create your first trip with 'create trip'.")
	fmt.Println("Offline planning only. Prices are USD; use one shared trip clock.")
	c.run()
}

func (c *Console) run() {
	for {
		if t := c.planner.findTrip(c.activeID); t != nil {
			fmt.Printf("\ntrip[%d:%s]> ", t.ID, t.Name)
		} else {
			fmt.Print("\nplanner> ")
		}
		if !c.scanner.Scan() {
			fmt.Println()
			c.finish()
			return
		}
		input := strings.TrimSpace(c.scanner.Text())
		words := strings.Fields(input)
		if len(words) == 0 {
			continue
		}
		command := strings.ToLower(strings.Join(words, " "))
		switch {
		case command == "exit" || command == "quit":
			c.finish()
			return
		case command == "help":
			printHelp()
		case command == "create trip":
			c.createTrip()
		case command == "list trips":
			c.listTrips()
		case command == "back":
			c.activeID = 0
			fmt.Println("Returned to the main planner.")
		case strings.HasPrefix(command, "open trip "):
			id, err := strconv.Atoi(words[len(words)-1])
			if len(words) != 3 || err != nil || c.planner.findTrip(id) == nil {
				fmt.Println("Trip not found. Use 'list trips', then 'open trip ID'.")
				continue
			}
			c.activeID = id
			printTrip(os.Stdout, *c.planner.findTrip(id))
		case command == "save":
			c.save()
		default:
			trip := c.planner.findTrip(c.activeID)
			if trip == nil {
				fmt.Println("Create or open a trip first. Type 'help' for commands.")
				continue
			}
			switch {
			case command == "show trip":
				printTrip(os.Stdout, *trip)
			case command == "add flight":
				c.addBooking(Flight)
			case command == "add hotel":
				c.addBooking(Hotel)
			case command == "add transportation" || command == "add transport":
				c.addBooking(Transport)
			case command == "add activity":
				c.addBooking(Activity)
			case command == "show itinerary":
				printItinerary(os.Stdout, *trip)
			case command == "show budget":
				printBudget(os.Stdout, *trip)
			case command == "check conflicts":
				printConflicts(os.Stdout, *trip)
			case command == "list bookings":
				showBookings(trip.sortedBookings())
			case strings.HasPrefix(command, "search "):
				showBookings(trip.search(strings.Join(words[1:], " ")))
			case strings.HasPrefix(command, "confirm booking "):
				c.updateStatus(words, Confirmed)
			case strings.HasPrefix(command, "cancel booking "):
				c.updateStatus(words, Cancelled)
			case command == "show offers":
				showOffers(*trip)
			case strings.HasPrefix(command, "add offer "):
				c.addOffer(words)
			default:
				fmt.Println("Unknown command. Type 'help' to see available commands.")
			}
		}
	}
}

func printHelp() {
	fmt.Println(`MAIN PLANNER
  create trip          Create a trip and enter its workspace
  list trips           Display all saved trips
  open trip ID         Open an existing trip (example: open trip 1)
  back                 Return to the main planner
  save                 Save to the local JSON file
  exit                 Close the application

INSIDE A TRIP
  show trip            Display trip details
  add flight           Enter an airline and flight details
  add hotel            Enter hotel and room details
  add transportation   Enter a car, shuttle, train, or other transfer
  add activity         Enter sightseeing, dining, or another activity
  show itinerary       Display the complete day-by-day itinerary
  show budget          View category costs and remaining budget
  check conflicts      Find overlapping reservations
  list bookings        Display all booking records and IDs
  search TEXT          Search trip bookings by name, place, or status
  confirm booking ID   Record an existing real-world confirmation
  cancel booking ID    Mark a planner record as cancelled

OPTIONAL OFFLINE DEMO
  show offers          Compare fictional offers (not live travel inventory)
  add offer CODE       Add a fictional offer to the plan

  help                 Show this command list`)
}

func (c *Console) save() {
	if err := savePlanner(c.path, c.planner); err != nil {
		fmt.Println("Could not save:", err)
		fmt.Println("Changes are still in memory. Try 'save' again.")
		c.dirty = true
		return
	}
	c.dirty = false
	fmt.Println("Saved to", c.path)
}
func (c *Console) finish() {
	if c.dirty {
		c.save()
	}
	if c.dirty {
		fmt.Fprintln(os.Stderr, "Warning: unsaved changes could not be written.")
	}
	fmt.Println("Goodbye! Safe travels.")
}

func (c *Console) prompt(label string) string {
	fmt.Print(label)
	if !c.scanner.Scan() {
		fmt.Println("\nInput ended. The unfinished entry was not added.")
		c.finish()
		os.Exit(0)
	}
	return strings.TrimSpace(c.scanner.Text())
}
func (c *Console) required(label string) string {
	for {
		value := c.prompt(label)
		if value != "" {
			return value
		}
		fmt.Println("This field cannot be empty.")
	}
}
func (c *Console) number(label string, min int, max int, defaultValue int) int {
	for {
		value := c.prompt(label)
		if value == "" && defaultValue >= min && defaultValue <= max {
			return defaultValue
		}
		n, err := strconv.Atoi(value)
		if err == nil && n >= min && n <= max {
			return n
		}
		fmt.Printf("Enter a whole number between %d and %d.\n", min, max)
	}
}
func (c *Console) amount(label string) int64 {
	for {
		value := c.prompt(label)
		n, err := parseMoney(value)
		if err == nil {
			return n
		}
		fmt.Println("Invalid price:", err)
	}
}
func (c *Console) date(label string, first string) string {
	for {
		value := c.prompt(label)
		parsed, err := parseDate(value)
		if err != nil {
			fmt.Println(err)
			continue
		}
		if parsed.Year() < 1900 || parsed.Year() > 9998 {
			fmt.Println("Use a year between 1900 and 9998.")
			continue
		}
		if first != "" && (value < first || value > addDays(first, 90)) {
			fmt.Println("End date must be on or after the start date, within 91 calendar days.")
			continue
		}
		return value
	}
}
func (c *Console) timestamp(label string, t Trip, after string, hotelCheckout bool) string {
	for {
		value := c.prompt(label)
		_, err := parseTime(value)
		if err != nil {
			fmt.Println(err)
			continue
		}
		if value[:10] < t.StartDate || value[:10] > t.EndDate {
			fmt.Println("Use a date within this trip:", t.StartDate, "to", t.EndDate)
			continue
		}
		if after == "" && value == t.EndDate+" 23:59" {
			fmt.Println("Start must leave time for the booking to end within the trip.")
			continue
		}
		if after != "" && value <= after {
			fmt.Println("End time must be later than start time.")
			continue
		}
		if hotelCheckout && after != "" && value[:10] <= after[:10] {
			fmt.Println("A hotel stay needs at least one night.")
			continue
		}
		return value
	}
}

func (c *Console) createTrip() {
	fmt.Println("\n--- CREATE A NEW TRIP ---")
	t := Trip{}
	t.Name = c.required("Trip name: ")
	t.Origin = c.required("Starting city / country: ")
	t.Country = c.required("Destination country (or countries): ")
	t.Destination = c.required("Destination cities (comma-separated): ")
	t.StartDate = c.date("Start date (YYYY-MM-DD): ", "")
	t.EndDate = c.date("End date (YYYY-MM-DD): ", t.StartDate)
	t.Travelers = c.number("Number of travelers: ", 1, 20, 0)
	t.BudgetCents = c.amount("Total group budget in USD: $")
	t.Purpose = c.prompt("Purpose (vacation, business, family, etc.; optional): ")
	t.Notes = c.prompt("Trip notes (optional): ")
	id, err := c.planner.addTrip(t)
	if err != nil {
		fmt.Println("Could not create trip:", err)
		return
	}
	c.activeID = id
	fmt.Printf("\nSUCCESS! Trip #%d created. You are now inside %s.\n", id, t.Name)
	printTrip(os.Stdout, *c.planner.findTrip(id))
	fmt.Println("Use 'add flight', 'add hotel', 'add transportation', or 'add activity'.")
	c.save()
}
func (c *Console) listTrips() {
	if len(c.planner.Trips) == 0 {
		fmt.Println("No trips yet. Use 'create trip'.")
		return
	}
	fmt.Println("\nYOUR TRIPS")
	for _, t := range c.planner.Trips {
		_, total, _ := t.spending()
		fmt.Printf("#%d %s | %s | %s to %s | %d traveler(s) | %s planned\n", t.ID, t.Name, t.Country, t.StartDate, t.EndDate, t.Travelers, money(total))
	}
}

func (c *Console) addBooking(category Category) {
	t := c.planner.findTrip(c.activeID)
	b := Booking{Category: category, Status: Planned}
	fmt.Printf("\n--- ADD %s TO %s ---\n", strings.ToUpper(string(category)), t.Name)
	fmt.Printf("Trip dates: %s to %s\n", t.StartDate, t.EndDate)
	switch category {
	case Flight:
		b.Provider = c.required("Airline: ")
		b.Name = c.required("Flight number (e.g. JL 12): ")
		b.From = c.required("Departure city / airport: ")
		b.To = c.required("Arrival city / airport: ")
		b.Start = c.timestamp("Departure (YYYY-MM-DD HH:MM): ", *t, "", false)
		b.End = c.timestamp("Arrival (YYYY-MM-DD HH:MM): ", *t, b.Start, false)
		class := c.prompt("Cabin class (optional): ")
		b.Detail = "Cabin: " + class
		b.Quantity = c.number(fmt.Sprintf("Passenger count [default %d]: ", t.Travelers), 1, t.Travelers, t.Travelers)
		b.UnitCents = c.amount("Price per passenger in USD: $")
	case Hotel:
		if t.StartDate == t.EndDate {
			fmt.Println("A same-day trip cannot include an overnight hotel stay.")
			return
		}
		b.Name = c.required("Hotel name: ")
		b.Provider = b.Name
		b.From = c.required("Hotel city / address: ")
		for {
			b.Start = c.timestamp("Check-in (YYYY-MM-DD HH:MM): ", *t, "", false)
			if b.Start[:10] < t.EndDate {
				break
			}
			fmt.Println("Check-in must be before the last trip date.")
		}
		b.End = c.timestamp("Check-out (YYYY-MM-DD HH:MM): ", *t, b.Start, true)
		room := c.required("Room type (e.g. double, suite): ")
		b.Detail = "Room type: " + room
		b.Quantity = c.number(fmt.Sprintf("Number of rooms [default %d]: ", (t.Travelers+1)/2), 1, 100, (t.Travelers+1)/2)
		b.UnitCents = c.amount("Price per room per night in USD: $")
		fmt.Printf("Hotel cost: %s (%s)\n", money(b.total()), b.priceLabel())
	case Transport:
		b.Name = c.required("Transportation type (train, taxi, rental car, etc.): ")
		b.Provider = c.required("Transportation provider: ")
		b.From = c.required("Pickup / departure location: ")
		b.To = c.required("Drop-off / arrival location: ")
		b.Start = c.timestamp("Start (YYYY-MM-DD HH:MM): ", *t, "", false)
		b.End = c.timestamp("End (YYYY-MM-DD HH:MM): ", *t, b.Start, false)
		b.Quantity = c.number("Number of tickets, vehicles or paid units [default 1]: ", 1, 100, 1)
		b.UnitCents = c.amount("Price per unit for the whole service in USD: $")
	case Activity:
		b.Name = c.required("Activity name: ")
		b.Provider = c.prompt("Tour operator / venue (optional): ")
		if b.Provider == "" {
			b.Provider = "Self-planned"
		}
		b.From = c.required("Activity location: ")
		b.Start = c.timestamp("Starts (YYYY-MM-DD HH:MM): ", *t, "", false)
		b.End = c.timestamp("Ends (YYYY-MM-DD HH:MM): ", *t, b.Start, false)
		b.Quantity = c.number(fmt.Sprintf("Participants [default %d]: ", t.Travelers), 1, t.Travelers, t.Travelers)
		b.UnitCents = c.amount("Cost per participant in USD (0 for free): $")
	}
	notes := c.prompt("Additional notes (optional): ")
	if notes != "" {
		if b.Detail != "" {
			b.Detail += " | "
		}
		b.Detail += notes
	}
	b.Reference = c.prompt("Existing booking reference (optional; blank if only planning): ")
	if b.Reference != "" {
		b.Status = Confirmed
	}
	c.storeBooking(b)
}
func (c *Console) storeBooking(b Booking) {
	id, err := c.planner.addBooking(c.activeID, b)
	if err != nil {
		fmt.Println("Could not add booking:", err)
		return
	}
	t := c.planner.findTrip(c.activeID)
	fmt.Println("\nSUCCESS! Booking added to", t.Name)
	printBooking(os.Stdout, *t.findBooking(id))
	for _, conflict := range t.conflicts() {
		if conflict.First.ID == id || conflict.Second.ID == id {
			fmt.Printf("WARNING: #%d %s overlaps #%d %s.\n", conflict.First.ID, conflict.First.Name, conflict.Second.ID, conflict.Second.Name)
		}
	}
	_, total, _ := t.spending()
	if total > t.BudgetCents {
		fmt.Println("WARNING: The trip is over budget by", money(total-t.BudgetCents))
	}
	c.save()
}
func showBookings(bookings []Booking) {
	if len(bookings) == 0 {
		fmt.Println("No matching bookings.")
		return
	}
	fmt.Println()
	for _, b := range bookings {
		printBooking(os.Stdout, b)
	}
}
func (c *Console) updateStatus(words []string, status string) {
	if len(words) != 3 {
		fmt.Println("Provide a booking ID, for example: confirm booking 1")
		return
	}
	id, err := strconv.Atoi(words[2])
	t := c.planner.findTrip(c.activeID)
	if err != nil || t.findBooking(id) == nil {
		fmt.Println("Booking not found. Use 'list bookings'.")
		return
	}
	reference := ""
	if status == Confirmed {
		reference = c.prompt("Existing confirmation/reference (optional): ")
	}
	if err := c.planner.changeStatus(c.activeID, id, status, reference); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Booking #%d marked %s in the planner. No provider was contacted.\n", id, status)
	c.save()
}
func showOffers(t Trip) {
	fmt.Println("\nFICTIONAL DEMO OFFERS -- not real prices, availability or reservations")
	for _, offer := range searchCatalog(t) {
		b := offer.Booking
		fmt.Printf("%-6s %-15s %-25s %s | %s | %s\n", offer.Code, b.Category, b.Name, money(b.total()), b.Start, b.location())
	}
	fmt.Println("Use 'add offer CODE' to add a demo record.")
}
func (c *Console) addOffer(words []string) {
	if len(words) != 3 {
		fmt.Println("Use 'add offer CODE'.")
		return
	}
	offer, err := findOffer(searchCatalog(*c.planner.findTrip(c.activeID)), strings.ToUpper(words[2]))
	if err != nil {
		fmt.Println(err)
		return
	}
	b := offer.Booking
	b.Detail = "Fictional demo offer | " + b.Detail
	c.storeBooking(b)
}
