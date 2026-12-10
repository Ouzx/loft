package sky

import (
	"testing"

	"github.com/stretchr/testify/require"
)

var (
	lisbon   = Point{38.72, -9.14}
	newYork  = Point{40.71, -74.01}
	auckland = Point{-36.85, 174.76}
	honolulu = Point{21.31, -157.86}
)

func TestKm(t *testing.T) {
	tests := map[string]struct {
		a, b Point
		km   float64
	}{
		"nowhere":                 {lisbon, lisbon, 0},
		"a degree on the equator": {Point{0, 0}, Point{0, 1}, 111.2},
		"pole to pole":            {Point{90, 0}, Point{-90, 0}, 20015},
		"over an ocean":           {lisbon, newYork, 5422},
		"over the date line":      {auckland, honolulu, 7063},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			require.InDelta(t, tt.km, Km(tt.a, tt.b), 15)
			require.InDelta(t, Km(tt.a, tt.b), Km(tt.b, tt.a), 0.001)
		})
	}
}

func TestAlong(t *testing.T) {
	tests := map[string]struct {
		a, b Point
		part float64
		want Point
	}{
		"at the start":           {lisbon, newYork, 0, lisbon},
		"at the end":             {lisbon, newYork, 1, newYork},
		"halfway on the equator": {Point{0, 10}, Point{0, 20}, 0.5, Point{0, 15}},
		"halfway over a pole":    {Point{80, 0}, Point{80, 180}, 0.5, Point{90, 0}},
		"over the date line":     {Point{0, 170}, Point{0, -170}, 0.75, Point{0, -175}},
		"nowhere":                {lisbon, lisbon, 0.5, lisbon},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := Along(tt.a, tt.b, tt.part)
			require.InDelta(t, tt.want.Lat, got.Lat, 0.001)
			if tt.want.Lat < 90 { // every longitude meets at a pole
				require.InDelta(t, tt.want.Lon, got.Lon, 0.001)
			}
		})
	}
}

// The short way from Lisbon to New York bends north: a straight line on the map is the long way.
func TestAlongBendsNorth(t *testing.T) {
	require.Greater(t, Along(lisbon, newYork, 0.5).Lat, 43.0)
}
