package sky

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNoon(t *testing.T) {
	at := func(d, h, m int) time.Time { return time.Date(2026, time.December, d, h, m, 0, 0, time.UTC) }
	tests := map[string]struct {
		lon       float64
		now, want time.Time
	}{
		"Greenwich in the morning":       {0, at(28, 7, 0), at(28, 12, 0)},
		"Greenwich just before midnight": {0, at(28, 23, 59), at(28, 12, 0)},
		"Greenwich at midnight":          {0, at(29, 0, 0), at(29, 12, 0)},
		"far east":                       {150, at(28, 5, 0), at(28, 2, 0)},
		"far east, tomorrow already":     {150, at(28, 20, 0), at(29, 2, 0)},
		"far west, still yesterday":      {-150, at(28, 3, 0), at(27, 22, 0)},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tt.want, Noon(Point{0, tt.lon}, tt.now))
		})
	}
}

func TestHalfDay(t *testing.T) {
	midsummer := time.Date(2026, time.June, 21, 12, 0, 0, 0, time.UTC)
	midwinter := time.Date(2026, time.December, 21, 12, 0, 0, 0, time.UTC)
	tests := map[string]struct {
		lat  float64
		noon time.Time
		want time.Duration
	}{
		"the equator":                {0, midwinter, 6*time.Hour + 4*time.Minute},
		"Berlin at midsummer":        {52.52, midsummer, 8*time.Hour + 25*time.Minute},
		"Berlin at midwinter":        {52.52, midwinter, 3*time.Hour + 50*time.Minute},
		"Longyearbyen, never dark":   {78.22, midsummer, 12 * time.Hour},
		"Longyearbyen, never light":  {78.22, midwinter, 0},
		"the south pole in December": {-90, midwinter, 12 * time.Hour},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			require.InDelta(t, tt.want.Minutes(), HalfDay(Point{Lat: tt.lat}, tt.noon).Minutes(), 3)
		})
	}
}
