# CSC 372 Part 3 — Demo guide

## 1. Introduction

I made a command-based travel itinerary planner in Go. My idea was to organize a trip the way someone would actually plan it, starting with the trip itself and then adding flights, hotels, transportation and activities. All the information gets combined into one itinerary.

## 2. Demonstrate a trip

Run `go run .`. Type `create trip` and enter the trip name, starting city, countries, destinations, dates, people, budget, purpose and notes. The prompt changes to `trip[1:Trip Name]>` because the trip has become active.

Type `add flight`, `add hotel`, `add transportation`, and `add activity`. Each command has different prompts because the information needed by a hotel is different from a flight. Enter the date and time in the format `2027-01-10 08:00`. A blank value is accepted only for optional fields or fields showing a default.

For a quicker demonstration, open the preloaded sample as described in README.md and type:

```text
open trip 1
show itinerary
show budget
check conflicts
list bookings
search museum
```

The sample has seven bookings and four days. Explain how it shows hotel check-in and checkout, each night's hotel, flight and transportation times, and activities sorted by time. The estimated total is $1,206.00.

## 3. Show the advanced features

- Add another activity from 09:30 to 10:30 on January 11 to overlap the walking tour. The planner prints a warning but still lets you keep the plan.
- Use `list bookings` to find the new activity's ID. Type `cancel booking ID` with that ID. It no longer counts toward the itinerary or budget.
- Type `show offers` to demonstrate the optional fictional catalog. Explain that four provider implementations use a common interface and run concurrently. Do not describe the example offers as actual reservations.
- Type `exit`, then rerun the same command with the same data file. Use `list trips` and `open trip 1` to show that the data was saved.

## 4. Possible questions from the TA

**What is a struct?**
A struct groups related values under one type. A Trip has dates, travelers, a budget and a slice of bookings.

**Why use slices instead of arrays?**
I do not know how many bookings a user will enter, so a slice can grow using append.

**How do you keep bookings inside the correct trip?**
The Console stores the active trip ID. When a user adds a booking, the Planner finds the corresponding trip by its ID, checks the booking, and appends it to that trip's slice.

**Why does a hotel cost work differently?**
A hotel price depends on the number of nights as well as the number of rooms. I calculate the nights using the check-in and checkout dates, then multiply by the price and room count.

**Why use integer cents?**
Decimal dollar prices can have rounding issues with floating point numbers. Integer cents let the program add amounts exactly.

**What is a Go interface?**
It describes a set of methods a type needs to implement. My four demo providers implement `offers(Trip) []Offer`, so I can treat all of them as Providers.

**What is a goroutine?**
A goroutine lets Go run a function concurrently. I use four goroutines to independently make demo offer lists. I do not assume they will finish in a particular order.

**What does a channel do?**
It allows goroutines to send values to another part of the program. The main catalog function receives offer lists through the channel and combines them.

**What does a WaitGroup do?**
It waits for all the provider goroutines to finish before the channel is closed. Otherwise, I might close the channel before a provider sends its results.

**How does the program save data?**
It converts the Planner struct to JSON using `json.MarshalIndent` and writes it to a file. When the program starts, `json.Unmarshal` reconstructs the structs and the saved records are validated.

**How does it detect conflicts?**
It sorts the bookings and compares start and end times. Two timed bookings overlap when each starts before the other ends. Cancelled bookings and rental car possession are ignored. Hotel stays are checked against other hotel stays, not against normal activities.

**Can it book flights or hotels?**
No. It is an offline planner. A future version could use travel APIs, but the current project deliberately uses manually entered bookings and fictional offers.

**What would I improve next?**
Time-zone conversion, more flexible group member assignments, live travel API integration, and a graphical interface could be added later.
