// Md Raihan Islam Siyam - CSC 372 Part 3
// Saves and loads trips using JSON files.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func loadPlanner(path string) (Planner, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return newPlanner(), nil
	}
	if err != nil {
		return Planner{}, err
	}
	var p Planner
	if err := json.Unmarshal(data, &p); err != nil {
		return Planner{}, err
	}
	if p.Version != 2 {
		return Planner{}, fmt.Errorf("unsupported data format; use a new data file")
	}
	tripIDs := make(map[int]bool)
	bookingIDs := make(map[int]bool)
	maxTrip, maxBooking := 0, 0
	for _, t := range p.Trips {
		if err := t.validate(); err != nil {
			return Planner{}, fmt.Errorf("invalid trip %d: %w", t.ID, err)
		}
		if t.ID <= 0 || tripIDs[t.ID] {
			return Planner{}, fmt.Errorf("invalid or duplicate trip ID")
		}
		tripIDs[t.ID] = true
		if t.ID > maxTrip {
			maxTrip = t.ID
		}
		for _, b := range t.Bookings {
			if err := t.validateBooking(b); err != nil {
				return Planner{}, fmt.Errorf("invalid booking %d: %w", b.ID, err)
			}
			if b.ID <= 0 || bookingIDs[b.ID] {
				return Planner{}, fmt.Errorf("invalid or duplicate booking ID")
			}
			bookingIDs[b.ID] = true
			if b.ID > maxBooking {
				maxBooking = b.ID
			}
		}
	}
	if p.NextTripID <= maxTrip || p.NextBookingID <= maxBooking {
		return Planner{}, fmt.Errorf("invalid saved ID counters")
	}
	return p, nil
}

func savePlanner(path string, p Planner) error {
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	// Write to a temporary file first so a failed write does not erase saved trips.
	file, err := os.CreateTemp(filepath.Dir(path), ".travel-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(data)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}
