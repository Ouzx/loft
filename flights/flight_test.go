package flights

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/Ouzx/loft/db"
	"github.com/Ouzx/loft/sky"
)

var left = time.Date(2026, time.December, 28, 6, 30, 0, 0, time.UTC)

// Ten degrees of the equator are 1,111.95 km: more than a day's flight at 80 km/h.
func row() db.GetFlightRow {
	return db.GetFlightRow{
		Letter: db.Letter{ID: "abc", FromName: "Ada", FromCity: "West", ToName: "Bo", ToCity: "East", Pigeon: "Dot", Left: left},
		Pigeon: db.Pigeon{Name: "Dot", Kmh: 80, Trait: "Small, and in a hurry"},
		ToLon:  10,
	}
}

func TestOf(t *testing.T) {
	const km = 1111.95
	lands := left.Add(25*time.Hour + 32*time.Minute + 58*time.Second)
	tests := map[string]struct {
		after time.Duration
		state State
		flown float64
		lon   float64
	}{
		"just left":             {0, Flying, 0, 0},
		"an hour out":           {time.Hour, Flying, 80, 0.719},
		"dusk, 11¼ hours later": {11*time.Hour + 15*time.Minute, Roosting, 900, 8.094},
		"fast asleep":           {18 * time.Hour, Roosting, 900, 8.094},
		"off again after dawn":  {24 * time.Hour, Flying, 988, 8.885},
		"landed":                {26 * time.Hour, Landed, km, 10},
		"landed long ago":       {10000 * time.Hour, Landed, km, 10},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := Of(row(), left.Add(tt.after))
			require.Equal(t, tt.state, got.State)
			require.Equal(t, tt.state == Roosting, got.Roosts != nil)
			require.InDelta(t, km, got.Km, 0.01)
			require.InDelta(t, tt.flown, got.FlownKm, 0.5)
			require.InDelta(t, tt.lon, got.At.Lon, 0.005)
			require.InDelta(t, 0, got.At.Lat, 0.001)
			require.WithinDuration(t, lands, got.Lands, 2*time.Second)
		})
	}
}

// The second it lands counts as landed: it's when the letter opens.
func TestOfLandsOnTheSecond(t *testing.T) {
	lands := Of(row(), left).Lands
	require.Equal(t, Flying, Of(row(), lands.Add(-time.Second)).State)
	require.Equal(t, Landed, Of(row(), lands).State)
}

func TestOfNamesBothEnds(t *testing.T) {
	got := Of(row(), left)
	require.Equal(t, Stop{"Ada", "West", sky.Point{}}, got.From)
	require.Equal(t, Stop{"Bo", "East", sky.Point{Lon: 10}}, got.To)
}
