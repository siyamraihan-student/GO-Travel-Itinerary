# Travel Planner and Itinerary Project

CSC 372 · Part 3 · Travel Itinerary Planner

**Author:** Md Raihan Islam Siyam ([siyamraihan-student](https://github.com/siyamraihan-student))

## Overview

The Go command-line interface is designed for offline trip planning. It accepts flight, lodging, ground transportation, and activity entries. Its commands cover day-by-day itineraries, budgets in USD, scheduling conflicts, and booking status. The interface also offers a fictional inventory demo.

## Source and build status

This copy contains the recovered `main.go` console entry point. It references planner models, JSON persistence, and reporting helpers that are missing from the recovered folder. A build requires those companion Go files.

Once the complete Go source and module are restored, run `go run .` from the project directory. The program defaults to `travel_trips.json`. An alternative file can be passed with `go run . my-trip.json`.

## Commands

| Command | Purpose |
| --- | --- |
| `create trip`, `list trips`, `open trip ID` | Create, list, and open trips |
| `add flight`, `add hotel`, `add transportation`, `add activity` | Enter itinerary items |
| `show itinerary`, `show budget`, `check conflicts` | Review the plan |
| `list bookings`, `search TEXT` | Find bookings |
| `confirm booking ID`, `cancel booking ID` | Update the status of a local booking record |
| `save`, `exit` | Save locally or close the planner |
