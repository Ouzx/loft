// Package letters takes letters in.
package letters

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Ouzx/loft/db"
	"github.com/Ouzx/loft/flights"
	"github.com/Ouzx/loft/web"
)

const (
	mostWords = 1000      // characters in a letter
	mostBytes = 64 * 1024 // of a request: a full letter fits, however it's escaped
)

var errAllOut = errors.New("every pigeon is out")

type person struct {
	Name string `json:"name"`
	City string `json:"city"`
}

type letter struct {
	From  person `json:"from"`
	To    person `json:"to"`
	Words string `json:"words"`
}

// Send answers POST /letters: the letter leaves at once, and the answer is its flight.
func Send(store *sql.DB, now func() time.Time) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in letter
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, mostBytes)).Decode(&in); err != nil {
			web.Refuse(w, http.StatusBadRequest, "That isn't a letter this loft can read.")
			return
		}
		cities, err := db.New(store).ListCities(r.Context())
		if err != nil {
			web.Fail(w, r, err)
			return
		}
		if why := in.problem(cities); why != "" {
			web.Refuse(w, http.StatusUnprocessableEntity, why)
			return
		}
		flight, err := release(r.Context(), store, in, now().UTC().Truncate(time.Second))
		if errors.Is(err, errAllOut) {
			web.Refuse(w, http.StatusServiceUnavailable, "Every pigeon is out. Try again when one has landed.")
			return
		}
		if err != nil {
			web.Fail(w, r, err)
			return
		}
		web.Reply(w, http.StatusCreated, flight)
	}
}

// problem is what's wrong with a letter, in a sentence, or nothing.
func (l letter) problem(cities []db.City) string {
	known := map[string]bool{}
	for _, city := range cities {
		known[city.Name] = true
	}
	switch length := utf8.RuneCountInString(l.Words); {
	case strings.TrimSpace(l.From.Name) == "" || strings.TrimSpace(l.To.Name) == "":
		return "A letter needs a name at both ends."
	case !known[l.From.City] || !known[l.To.City]:
		return "The pigeons don't know that city."
	case l.From.City == l.To.City:
		return "Both ends are in the same city. Take a walk."
	case strings.TrimSpace(l.Words) == "":
		return "The letter is empty."
	case length > mostWords:
		return "The letter is too heavy: 1000 characters at most."
	}
	return ""
}

// release ties the letter to a free pigeon. Both happen in one transaction, so no pigeon gets two letters.
func release(ctx context.Context, store *sql.DB, in letter, now time.Time) (flights.Flight, error) {
	tx, err := store.BeginTx(ctx, nil)
	if err != nil {
		return flights.Flight{}, err
	}
	defer tx.Rollback()
	q := db.New(tx)

	pigeon, err := freePigeon(ctx, q, now)
	if err != nil {
		return flights.Flight{}, err
	}
	viaLat, viaLon, err := detour(ctx, q, in, now)
	if err != nil {
		return flights.Flight{}, err
	}
	id := rand.Text()
	if err := q.AddLetter(ctx, db.AddLetterParams{
		ID:       id,
		FromName: in.From.Name,
		FromCity: in.From.City,
		ToName:   in.To.Name,
		ToCity:   in.To.City,
		Words:    in.Words,
		Pigeon:   pigeon,
		Left:     now,
		ViaLat:   viaLat,
		ViaLon:   viaLon,
	}); err != nil {
		return flights.Flight{}, err
	}
	row, err := q.GetFlight(ctx, id)
	if err != nil {
		return flights.Flight{}, err
	}
	return flights.Of(row, now), tx.Commit()
}

// freePigeon is the one that has rested longest. A pigeon is free once its last letter has landed;
// the way back is by train, and off the clock.
func freePigeon(ctx context.Context, q *db.Queries, now time.Time) (string, error) {
	names, err := q.ListPigeonsByRest(ctx)
	if err != nil {
		return "", err
	}
	for _, name := range names {
		last, err := q.GetLastFlight(ctx, name)
		if errors.Is(err, sql.ErrNoRows) {
			return name, nil // its first letter
		}
		if err != nil {
			return "", err
		}
		if flights.Of(db.GetFlightRow(last), now).State == flights.Landed {
			return name, nil
		}
	}
	return "", errAllOut
}
