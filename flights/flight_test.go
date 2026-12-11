package flights

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/Ouzx/loft/db"
	"github.com/Ouzx/loft/sky"
)

var left = time.Date(2026, time.December, 11, 9, 0, 0, 0, time.UTC)

// A quarter of the equator is 10,007.5 km: 125 hours and 5 and a half minutes at 80 km/h.
func row() db.GetFlightRow {
	return db.GetFlightRow{
		Letter: db.Letter{ID: "abc", FromName: "Ada", FromCity: "West", ToName: "Bo", ToCity: "East", Pigeon: "Dot", Left: left},
		Pigeon: db.Pigeon{Name: "Dot", Kmh: 80, Trait: "Small, and in a hurry"},
		ToLon:  90,
	}
}

func TestOf(t *testing.T) {
	const km = 10007.56
	tests := map[string]struct {
		after time.Duration
		state State
		flown float64
		lon   float64
	}{
		"just left":       {0, Flying, 0, 0},
		"an hour out":     {time.Hour, Flying, 80, 0.719},
		"halfway":         {62*time.Hour + 32*time.Minute + 50*time.Second, Flying, km / 2, 45},
		"about to land":   {125 * time.Hour, Flying, 10000, 89.932},
		"landed":          {126 * time.Hour, Landed, km, 90},
		"landed long ago": {10000 * time.Hour, Landed, km, 90},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := Of(row(), left.Add(tt.after))
			require.Equal(t, tt.state, got.State)
			require.InDelta(t, km, got.Km, 0.01)
			require.InDelta(t, tt.flown, got.FlownKm, 0.05)
			require.InDelta(t, tt.lon, got.At.Lon, 0.001)
			require.InDelta(t, 0, got.At.Lat, 0.001)
			require.WithinDuration(t, left.Add(125*time.Hour+5*time.Minute+40*time.Second), got.Lands, 2*time.Second)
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
	require.Equal(t, Stop{"Bo", "East", sky.Point{Lon: 90}}, got.To)
}
