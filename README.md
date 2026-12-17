# Travel Planner and Itinerary Project

- **Name:** Md Raihan Islam Siyam ([siyamraihan-student](https://github.com/siyamraihan-student))
- **Course:** CSC 372 — Comparative Programming Languages
- **Project:** Part 3 (creative Go program)
- **Language:** Go (Golang)

## About the program

For my creative program, I wanted to build something that I could actually use for planning a trip. The idea is to have one place where I can create a trip and organize flights, hotels, transportation, and activities. Instead of using a numbered menu, I made a command-based interface. After creating a trip, the program automatically opens it. All the bookings I add after that belong to the active trip.

The program takes the information I enter, sorts everything by date and time, calculates the overall cost, and shows a complete day-by-day itinerary. It also saves the information in a JSON file so I can open the trip again later. I added a small fictional offer system to explore Go's interfaces, goroutines, and channels.

## Running the program

1. Install Go 1.23 or newer from https://go.dev/dl/.
2. Open the folder containing `go.mod` in your terminal.
3. Run:

```bash
go run .
```

The application creates `travel_trips.json` when the first trip is saved. It uses only Go's standard library, so there are no external packages, API keys, or accounts required.

## Commands

### Main planner

| Command | What it does |
|---|---|
| `create trip` | Enter trip information and automatically open the new trip. |
| `list trips` | List all saved trips and their IDs. |
| `open trip 1` | Open trip number 1; replace 1 with the appropriate ID. |
| `back` | Close the active workspace and go back to the main planner. |
| `save` | Save the planner to its local JSON file. |
| `exit` | Close the program. |
| `help` | Show the available commands. |

### Inside a trip

| Command | What it does |
|---|---|
| `show trip` | Display country, cities, travel dates, travelers, budget and notes. |
| `add flight` | Enter airline, flight number, airports, times, cabin, passenger count and fare. |
| `add hotel` | Enter hotel, address, check-in, check-out, room type, room count and nightly rate. |
| `add transportation` | Enter a train, rental car, taxi, shuttle or other service, with pickup/drop-off information and price. |
| `add activity` | Enter a tour, attraction, restaurant visit or other activity, with its time, location and price. |
| `show itinerary` | Display every day of the trip, including hotel check-in, overnight stays and checkout. |
| `show budget` | Show spending by category, remaining budget and average cost per traveler. |
| `check conflicts` | Find possible overlapping bookings. |
| `list bookings` | List all booking records and their unique IDs. |
| `search museum` | Search booking names, providers, places, details, dates and statuses. |
| `confirm booking 1` | Record that a booking has been confirmed elsewhere. An existing reference may be supplied. |
| `cancel booking 1` | Mark a booking as cancelled in this planner. |
| `show offers` | Display fictional offers from the four demonstration providers. |
| `add offer H1` | Add a selected fictional offer to the active trip. |

## Trip and booking information

When I create a trip, I enter a name, starting location, destination country or countries, destination cities, start and end dates, number of travelers, budget, purpose and optional notes. I can then add any number of flights, hotels, transportation records and activities in any order. The planner sorts them when it displays the itinerary.

Dates use `YYYY-MM-DD`, and booking times use `YYYY-MM-DD HH:MM` in 24-hour format. All prices use USD. The program accepts dates between 1900 and 9998, trips of up to 91 calendar days, and groups of up to 20 people.

## Cost calculation

| Category | Calculation |
|---|---|
| Flight | Fare per passenger × passengers |
| Hotel | Nightly rate per room × number of rooms × number of nights |
| Transportation | Price per paid unit (ticket, vehicle, etc.) × number of units |
| Activity | Price per participant × participants |

I used integer cents for money rather than `float64` so amounts such as $19.99 can be added exactly. Cancelled bookings are excluded from the itinerary and budget. The confirmed total is the cost of records marked confirmed, not a statement about actual payments.

## Try the example trip

The example folder has a fictional four-day California trip for two travelers, with seven bookings. The expected estimated total is $1,206.00, with $594.00 remaining from a $1,800 budget.

To open the sample without modifying the original file:

**macOS / Linux:**

```bash
cp examples/sample_trips.json demo.json
go run . demo.json
```

**Windows PowerShell:**

```powershell
Copy-Item examples/sample_trips.json demo.json
go run . demo.json
```

Then enter:

```text
open trip 1
show itinerary
show budget
check conflicts
show offers
exit
```

The file `examples/demo_commands.txt` has all the input to create the sample trip from scratch. `examples/demo_output.txt` contains the actual output from a successful run. To replay it on macOS/Linux, choose a new file name that does not exist yet:

```bash
go run . new-demo.json < examples/demo_commands.txt
```

## Go language features I used

- **Structs:** `Trip`, `Booking`, and `Planner` store related information. A `Category` distinguishes the booking types.
- **Slices:** Each trip has a slice of its bookings. The planner has a slice of all the trips.
- **Maps:** The budget function groups money by category, and the file reader uses maps to check for repeated IDs.
- **Methods and pointers:** Methods such as `addBooking` modify the planner through a pointer. Read-only calculations can use value receivers.
- **Interfaces:** Four fictional offer providers implement the same `Provider` interface. The planner can use them through one common type.
- **Goroutines and channels:** The optional catalog runs four independent provider searches concurrently. Each goroutine sends back its own results through a channel. A `sync.WaitGroup` ensures the channel closes only after all providers finish.
- **Error handling:** Input and file operations return errors rather than assuming everything worked.
- **Sorting and time:** The itinerary uses Go's `sort` and `time` packages to order bookings and calculate dates and hotel nights.
- **JSON and file I/O:** The `encoding/json` package saves and loads trips, and a temporary file is written before replacing existing saved data.

## Files

- `main.go` — command loop, active trip workspace and input prompts.
- `models.go` — structs, validation, money calculations and booking methods.
- `itinerary.go` — daily itinerary, budget calculations and schedule conflict checks.
- `catalog.go` — optional fictional providers and concurrent catalog search.
- `storage.go` — JSON file saving and loading.
- `planner_test.go` — automated tests for the core logic.
- `go.mod` — Go module information.
- `DEMO_GUIDE.md` — short demonstration and language feature explanations.
- `examples/` — sample trip, replay input and recorded output.

## Testing

```bash
go test -v ./...
go vet ./...
go build ./...
```

The automated tests check trip creation, invalid input, all four booking types, money calculations, sorting, searching, conflict checks, hotel nights and itinerary output, saving and reloading, and concurrent provider searches.

## Limitations

This is an offline planning tool, not a travel booking website. It does not contact airlines, hotels or other providers, and it cannot actually book or cancel a reservation. The optional catalog contains invented providers, schedules and prices for demonstration only. A reference is entered by the user, rather than generated as a real reservation.

All booking times should be converted to one shared trip clock before entering them, because the planner does not convert time zones. All costs are in USD, with no live exchange rates or tax calculation. The overlap check assumes bookings concern the same travel group; hotel stays and rental car possession are not treated like timed activities. It does not calculate transit buffers or verify that a route is physically possible. The saved file format differs from the earlier basic activity-only planner.

The project is separate from the Part 2 maze program. The exact Part 3 handout should be checked before submission.
