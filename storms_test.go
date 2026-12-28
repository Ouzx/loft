package main

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/Ouzx/loft/db"
	"github.com/Ouzx/loft/flights"
)

func brew(storm db.Storm) string {
	body, _ := json.Marshal(storm)
	return string(body)
}

func TestReportAStorm(t *testing.T) {
	l := open(t)
	gerald := db.Storm{Name: "Gerald", Lat: 50, Lon: -30, RadiusKm: 300, Until: l.now.Add(48 * time.Hour)}
	with := func(change func(*db.Storm)) string {
		storm := gerald
		change(&storm)
		return brew(storm)
	}
	tests := []struct {
		name, body string
		status     int
	}{
		{"not json", "whoosh", http.StatusBadRequest},
		{"no name", with(func(s *db.Storm) { s.Name = "" }), http.StatusUnprocessableEntity},
		{"off the map", with(func(s *db.Storm) { s.Lat = 91 }), http.StatusUnprocessableEntity},
		{"too small", with(func(s *db.Storm) { s.RadiusKm = 0 }), http.StatusUnprocessableEntity},
		{"over already", with(func(s *db.Storm) { s.Until = l.now }), http.StatusUnprocessableEntity},
		{"a storm", brew(gerald), http.StatusCreated},
		{"the same one, bigger", with(func(s *db.Storm) { s.RadiusKm = 400 }), http.StatusCreated},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var answer any
			l.ask("POST", "/storms", tt.body, tt.status, &answer)
		})
	}

	var raging []db.Storm
	l.ask("GET", "/storms", "", http.StatusOK, &raging)
	require.Len(t, raging, 1, "reported twice, and still one storm")
	require.InDelta(t, 400, raging[0].RadiusKm, 0)

	l.now = gerald.Until
	l.ask("GET", "/storms", "", http.StatusOK, &raging)
	require.Empty(t, raging)
}

func TestALetterFliesAroundAStorm(t *testing.T) {
	l := open(t)
	straight := l.send("Lisbon", "New York")

	var answer db.Storm
	gerald := db.Storm{Name: "Gerald", Lat: 45, Lon: -40, RadiusKm: 400, Until: l.now.Add(48 * time.Hour)}
	l.ask("POST", "/storms", brew(gerald), http.StatusCreated, &answer)
	around := l.send("Lisbon", "New York")
	require.Greater(t, around.Km, straight.Km+50)

	var same flights.Flight
	l.ask("GET", "/flights/"+straight.ID, "", http.StatusOK, &same)
	require.Equal(t, straight, same, "a pigeon in the air keeps its way")

	l.now = gerald.Until
	require.InDelta(t, straight.Km, l.send("Lisbon", "New York").Km, 0.01, "the storm is over")
}
