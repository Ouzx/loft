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
	Flying State = "flying"
	Landed State = "landed"
)

// Stop is an end of a flight: a person, and their city.
type Stop struct {
	Name string `json:"name"`
	City string `json:"city"`
	sky.Point
}

// Flight is what anyone may know of a letter on its way.
type Flight struct {
	ID      string    `json:"id"`
	State   State     `json:"state"`
	Pigeon  db.Pigeon `json:"pigeon"`
	From    Stop      `json:"from"`
	To      Stop      `json:"to"`
	Left    time.Time `json:"left"`
	Lands   time.Time `json:"lands"`
	Km      float64   `json:"km"`
	FlownKm float64   `json:"flownKm"`
	At      sky.Point `json:"at"`
}

// Of is the flight of a stored letter, as it stands now.
func Of(row db.GetFlightRow, now time.Time) Flight {
	letter, pigeon := row.Letter, row.Pigeon
	from := Stop{letter.FromName, letter.FromCity, sky.Point{Lat: row.FromLat, Lon: row.FromLon}}
	to := Stop{letter.ToName, letter.ToCity, sky.Point{Lat: row.ToLat, Lon: row.ToLon}}

	kmh := float64(pigeon.Kmh)
	way := sky.Way{from.Point, to.Point}
	if letter.ViaLat != nil && letter.ViaLon != nil {
		way = sky.Way{from.Point, {Lat: *letter.ViaLat, Lon: *letter.ViaLon}, to.Point}
	}
	km := way.Km()
	lands := letter.Left.Add(hours(km / kmh)).Round(time.Second)
	state, flown := Flying, min(now.Sub(letter.Left).Hours()*kmh, km)
	if !now.Before(lands) {
		state, flown = Landed, km
	}

	return Flight{
		ID:      letter.ID,
		State:   state,
		Pigeon:  pigeon,
		From:    from,
		To:      to,
		Left:    letter.Left,
		Lands:   lands,
		Km:      km,
		FlownKm: flown,
		At:      way.At(flown),
	}
}

func hours(h float64) time.Duration {
	return time.Duration(h * float64(time.Hour))
}
