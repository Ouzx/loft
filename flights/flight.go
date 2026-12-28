// Package flights says where a pigeon is. Nothing here ticks: a flight is worked out from
// its letter, its pigeon and the clock each time someone asks.
package flights

import (
	"time"

	"github.com/Ouzx/loft/db"
	"github.com/Ouzx/loft/sky"
)

// State is what a pigeon is doing.
type State string

const (
	Flying   State = "flying"
	Roosting State = "roosting"
	Landed   State = "landed"
)

// Stop is an end of a flight: a person, and their city.
type Stop struct {
	Name string `json:"name"`
	City string `json:"city"`
	sky.Point
}

// Flight is what anyone may know of a letter on its way.
type Flight struct {
	db.Letter
	State   State     `json:"state"`
	Pigeon  db.Pigeon `json:"pigeon"`
	From    Stop      `json:"from"`
	To      Stop      `json:"to"`
	Lands   time.Time `json:"lands"`
	Km      float64   `json:"km"`
	FlownKm float64   `json:"flownKm"`
	At      sky.Point `json:"at"`
	Roosts  *Roost    `json:"roosts,omitempty"`
}

// Of is the flight of a stored letter, as it stands now.
func Of(row db.GetFlightRow, now time.Time) Flight {
	letter, pigeon := row.Letter, row.Pigeon
	from := Stop{letter.FromName, letter.FromCity, sky.Point{Lat: row.FromLat, Lon: row.FromLon}}
	to := Stop{letter.ToName, letter.ToCity, sky.Point{Lat: row.ToLat, Lon: row.ToLon}}

	route := sky.Between(from.Point, to.Point)
	trip := fly(route, float64(pigeon.Kmh), letter.Left, now)
	state, flown := Flying, trip.flown
	if trip.roost != nil {
		state = Roosting
	}
	if !now.Before(trip.lands) {
		state, flown = Landed, route.Km
	}

	return Flight{
		Letter:  letter,
		State:   state,
		Pigeon:  pigeon,
		From:    from,
		To:      to,
		Lands:   trip.lands,
		Km:      route.Km,
		FlownKm: flown,
		At:      route.At(flown),
		Roosts:  trip.roost,
	}
}

func hours(h float64) time.Duration {
	return time.Duration(h * float64(time.Hour))
}
