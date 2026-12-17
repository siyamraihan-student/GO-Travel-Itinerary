// Md Raihan Islam Siyam - CSC 372 Part 3
// Builds the daily itinerary and calculates trip costs.
package main

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

type Event struct {
	Time    string
	Label   string
	Booking Booking
}

type Conflict struct {
	First  Booking
	Second Booking
}

// A rental car can be held during other plans, like a hotel room.
func isRental(b Booking) bool {
	return b.Category == Transport && strings.Contains(strings.ToLower(b.Name), "rental")
}

func (t Trip) conflicts() []Conflict {
	result := []Conflict{}
	bookings := t.sortedBookings()
	for i := 0; i < len(bookings); i++ {
		a := bookings[i]
		if a.Status == Cancelled || isRental(a) {
			continue
		}
		for j := i + 1; j < len(bookings); j++ {
			b := bookings[j]
			if b.Start >= a.End {
				break
			}
			if b.Status == Cancelled || isRental(b) {
				continue
			}
			// Staying at a hotel does not prevent going out for an activity.
			if (a.Category == Hotel) != (b.Category == Hotel) {
				continue
			}
			if a.Start < b.End && b.Start < a.End {
				result = append(result, Conflict{a, b})
			}
		}
	}
	return result
}

func (t Trip) spending() (map[Category]int64, int64, int64) {
	amounts := make(map[Category]int64)
	var total, confirmed int64
	for _, b := range t.Bookings {
		if b.Status == Cancelled {
			continue
		}
		amounts[b.Category] += b.total()
		total += b.total()
		if b.Status == Confirmed {
			confirmed += b.total()
		}
	}
	return amounts, total, confirmed
}

func (t Trip) eventsForDay(day string) []Event {
	events := []Event{}
	for _, b := range t.Bookings {
		if b.Status == Cancelled {
			continue
		}
		startDay, endDay := b.Start[:10], b.End[:10]
		if day == startDay {
			label := string(b.Category)
			if b.Category == Hotel {
				label = "Hotel check-in"
			}
			events = append(events, Event{b.Start[11:], label, b})
		}
		if day == endDay && (b.Category == Hotel || startDay != endDay) {
			label := "End of " + strings.ToLower(string(b.Category))
			if b.Category == Hotel {
				label = "Hotel check-out"
			}
			if b.Category == Flight {
				label = "Flight arrival"
			}
			events = append(events, Event{b.End[11:], label, b})
		}
	}
	sort.SliceStable(events, func(i, j int) bool {
		if events[i].Time == events[j].Time {
			return events[i].Booking.ID < events[j].Booking.ID
		}
		return events[i].Time < events[j].Time
	})
	return events
}

func printTrip(w io.Writer, t Trip) {
	fmt.Fprintf(w, "\n%s [Trip #%d]\n", t.Name, t.ID)
	fmt.Fprintf(w, "Origin: %s | Country: %s\nDestinations: %s\n", t.Origin, t.Country, t.Destination)
	fmt.Fprintf(w, "Dates: %s to %s (%d days) | Travelers: %d\n", t.StartDate, t.EndDate, daysBetween(t.StartDate, t.EndDate)+1, t.Travelers)
	if t.Purpose != "" {
		fmt.Fprintf(w, "Purpose: %s\n", t.Purpose)
	}
	if t.Notes != "" {
		fmt.Fprintf(w, "Notes: %s\n", t.Notes)
	}
	fmt.Fprintf(w, "Budget: %s USD\n", money(t.BudgetCents))
}

func printBooking(w io.Writer, b Booking) {
	fmt.Fprintf(w, "#%d [%s] %s | %s | %s\n", b.ID, b.Category, b.Name, b.Status, money(b.total()))
	fmt.Fprintf(w, "   %s to %s | %s | Provider: %s\n", b.Start, b.End, b.location(), b.Provider)
	fmt.Fprintf(w, "   %s\n", b.priceLabel())
	if b.Detail != "" {
		fmt.Fprintf(w, "   %s\n", b.Detail)
	}
	if b.Reference != "" {
		fmt.Fprintf(w, "   Reference: %s\n", b.Reference)
	}
}

func printItinerary(w io.Writer, t Trip) {
	fmt.Fprintln(w, "\n============================================================")
	fmt.Fprintln(w, "                  COMPLETE TRIP ITINERARY")
	fmt.Fprintln(w, "============================================================")
	printTrip(w, t)
	for day := t.StartDate; day <= t.EndDate; day = addDays(day, 1) {
		date, _ := parseDate(day)
		fmt.Fprintf(w, "\nDAY %d - %s, %s\n", daysBetween(t.StartDate, day)+1, date.Weekday(), day)
		fmt.Fprintln(w, "------------------------------------------------------------")
		events := t.eventsForDay(day)
		if len(events) == 0 {
			fmt.Fprintln(w, "  No timed plans. Free time!")
		}
		for _, event := range events {
			b := event.Booking
			fmt.Fprintf(w, "  %s  %-19s %s (#%d)\n", event.Time, event.Label, b.Name, b.ID)
			fmt.Fprintf(w, "         %s | %s | %s\n", b.location(), b.Provider, b.Status)
			if b.Start[:10] == day {
				fmt.Fprintf(w, "         Ends: %s | Total: %s\n", b.End, money(b.total()))
				if b.Detail != "" {
					fmt.Fprintf(w, "         %s\n", b.Detail)
				}
				if b.Reference != "" {
					fmt.Fprintf(w, "         Reference: %s\n", b.Reference)
				}
			}
		}
		for _, b := range t.Bookings {
			if b.Category == Hotel && b.Status != Cancelled && b.Start[:10] <= day && day < b.End[:10] {
				fmt.Fprintf(w, "  Overnight: %s (%d room(s))\n", b.Name, b.Quantity)
			}
		}
	}
	printBudget(w, t)
	printConflicts(w, t)
	fmt.Fprintln(w, "\nNote: cancelled bookings are excluded. Times use one shared trip clock.")
}

func printBudget(w io.Writer, t Trip) {
	amounts, total, confirmed := t.spending()
	fmt.Fprintln(w, "\nBUDGET SUMMARY (USD)")
	fmt.Fprintln(w, "------------------------------------------------------------")
	for _, category := range categories {
		fmt.Fprintf(w, "  %-20s %12s\n", category, money(amounts[category]))
	}
	fmt.Fprintf(w, "  %-20s %12s\n", "Estimated total", money(total))
	fmt.Fprintf(w, "  %-20s %12s\n", "Marked confirmed", money(confirmed))
	fmt.Fprintf(w, "  %-20s %12s\n", "Trip budget", money(t.BudgetCents))
	fmt.Fprintf(w, "  %-20s %12s\n", "Average per traveler", money((total+int64(t.Travelers)/2)/int64(t.Travelers)))
	if total > t.BudgetCents {
		fmt.Fprintf(w, "  OVER BUDGET by %s\n", money(total-t.BudgetCents))
	} else {
		fmt.Fprintf(w, "  Remaining: %s\n", money(t.BudgetCents-total))
	}
}

func printConflicts(w io.Writer, t Trip) {
	fmt.Fprintln(w, "\nSCHEDULE CHECK")
	conflicts := t.conflicts()
	if len(conflicts) == 0 {
		fmt.Fprintln(w, "  No overlapping timed bookings found.")
		return
	}
	for _, conflict := range conflicts {
		fmt.Fprintf(w, "  Warning: #%d %s overlaps #%d %s.\n", conflict.First.ID, conflict.First.Name, conflict.Second.ID, conflict.Second.Name)
	}
}
