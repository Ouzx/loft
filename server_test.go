package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/Ouzx/loft/db"
	"github.com/Ouzx/loft/flights"
)

// loft is a whole server on an empty database, with a clock the test holds.
type loft struct {
	t       *testing.T
	now     time.Time
	handler http.Handler
}

func open(t *testing.T) *loft {
	store, err := db.Open(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { store.Close() })
	l := &loft{t: t, now: time.Date(2026, time.December, 14, 9, 0, 0, 0, time.UTC)}
	l.handler = routes(store, func() time.Time { return l.now })
	return l
}

// ask sends a request, checks the status, and reads the answer into out.
func (l *loft) ask(method, path, body string, status int, out any) {
	l.t.Helper()
	w := httptest.NewRecorder()
	l.handler.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	require.Equal(l.t, status, w.Code, w.Body.String())
	require.NoError(l.t, json.Unmarshal(w.Body.Bytes(), out))
}

func (l *loft) send(from, to string) flights.Flight {
	l.t.Helper()
	var flight flights.Flight
	l.ask("POST", "/letters", write(from, to, "The bread is ready."), http.StatusCreated, &flight)
	return flight
}

func write(from, to, words string) string {
	body, _ := json.Marshal(map[string]any{
		"from": map[string]string{"name": "Ada", "city": from}, "to": map[string]string{"name": "Bo", "city": to}, "words": words,
	})
	return string(body)
}

func TestALetterFlies(t *testing.T) {
	l := open(t)
	sent := l.send("Paris", "London")
	require.Equal(t, flights.Flying, sent.State)
	require.InDelta(t, 343, sent.Km, 3)

	var flight flights.Flight
	l.now = l.now.Add(time.Hour)
	l.ask("GET", "/flights/"+sent.ID, "", http.StatusOK, &flight)
	require.Equal(t, flights.Flying, flight.State)
	require.InDelta(t, sent.Pigeon.Kmh, flight.FlownKm, 0.01)

	l.now = sent.Lands
	l.ask("GET", "/flights/"+sent.ID, "", http.StatusOK, &flight)
	require.Equal(t, flights.Landed, flight.State)
}

func TestLettersTheLoftRefuses(t *testing.T) {
	tests := map[string]struct {
		body   string
		status int
	}{
		"not json":        {"coo", http.StatusBadRequest},
		"no names":        {`{"from":{"city":"Paris"},"to":{"city":"London"},"words":"Hi"}`, http.StatusUnprocessableEntity},
		"no such city":    {write("Paris", "Atlantis", "Hi"), http.StatusUnprocessableEntity},
		"the same city":   {write("Paris", "Paris", "Hi"), http.StatusUnprocessableEntity},
		"no words":        {write("Paris", "London", " "), http.StatusUnprocessableEntity},
		"too many words":  {write("Paris", "London", strings.Repeat("ö", 1001)), http.StatusUnprocessableEntity},
		"just few enough": {write("Paris", "London", strings.Repeat("ö", 1000)), http.StatusCreated},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var answer struct{ Error string }
			open(t).ask("POST", "/letters", tt.body, tt.status, &answer)
			require.Equal(t, tt.status != http.StatusCreated, answer.Error != "")
		})
	}
}

func TestAPigeonCarriesOneLetterAtATime(t *testing.T) {
	l := open(t)
	var pigeons []db.Pigeon
	l.ask("GET", "/pigeons", "", http.StatusOK, &pigeons)

	out := map[string]bool{}
	first := l.send("Paris", "London")
	out[first.Pigeon.Name] = true
	for range len(pigeons) - 1 {
		out[l.send("Lisbon", "Tokyo").Pigeon.Name] = true
	}
	require.Len(t, out, len(pigeons), "each letter got a pigeon of its own")

	var refused struct{ Error string }
	l.ask("POST", "/letters", write("Rome", "Cairo", "Hi"), http.StatusServiceUnavailable, &refused)

	l.now = first.Lands
	require.Equal(t, first.Pigeon, l.send("Rome", "Cairo").Pigeon, "the first to land flies again")
}

func TestNothingHere(t *testing.T) {
	l := open(t)
	var answer struct{ Error string }
	l.ask("GET", "/flights/nope", "", http.StatusNotFound, &answer)
	l.ask("GET", "/letters/nope", "", http.StatusNotFound, &answer)
	l.ask("GET", "/eggs", "", http.StatusNotFound, &answer)
	l.ask("DELETE", "/letters", "", http.StatusMethodNotAllowed, &answer)
	require.NotEmpty(t, answer.Error)
}

func TestALetterStaysShutUntilItLands(t *testing.T) {
	l := open(t)
	sent := l.send("Paris", "London")

	tests := []struct {
		name   string
		now    time.Time
		status int
		words  string
	}{
		{"just left", sent.Left, http.StatusTooEarly, ""},
		{"a second early", sent.Lands.Add(-time.Second), http.StatusTooEarly, ""},
		{"landed", sent.Lands, http.StatusOK, "The bread is ready."},
		{"a year later", sent.Lands.AddDate(1, 0, 0), http.StatusOK, "The bread is ready."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l.now = tt.now
			var answer struct{ Words, Error string }
			l.ask("GET", "/letters/"+sent.ID, "", tt.status, &answer)
			require.Equal(t, tt.words, answer.Words)
			require.Equal(t, tt.words == "", answer.Error != "")
		})
	}
}
