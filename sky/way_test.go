package sky

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWay(t *testing.T) {
	way := Way{{0, 0}, {0, 10}, {10, 10}}
	require.InDelta(t, 2*1111.95, way.Km(), 0.1)
	tests := map[string]struct {
		km   float64
		want Point
	}{
		"at the start":      {0, Point{0, 0}},
		"on the first half": {555.98, Point{0, 5}},
		"at the corner":     {1111.95, Point{0, 10}},
		"on the second":     {1667.93, Point{5, 10}},
		"past the end":      {9999, Point{10, 10}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := way.At(tt.km)
			require.InDelta(t, tt.want.Lat, got.Lat, 0.001)
			require.InDelta(t, tt.want.Lon, got.Lon, 0.001)
		})
	}
}

func TestAround(t *testing.T) {
	west, east := Point{0, 0}, Point{0, 40}
	tests := map[string]struct {
		middle Point
		radius float64
		needed bool
		lat    float64 // which side it passes on, and how far out
	}{
		"far from the way":     {Point{20, 20}, 300, false, 0},
		"just clear of it":     {Point{3, 20}, 300, false, 0},
		"on the way, north":    {Point{1, 20}, 300, true, -3.05},
		"on the way, south":    {Point{-1, 20}, 300, true, 3.05},
		"right on the way":     {Point{0, 20}, 300, true, 4.05},
		"over the first city":  {Point{0, 1}, 300, false, 0},
		"over the second city": {Point{0, 39}, 300, false, 0},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			by, needed := Around(west, east, tt.middle, tt.radius)
			require.Equal(t, tt.needed, needed)
			if !needed {
				return
			}
			require.InDelta(t, tt.lat, by.Lat, 0.01)
			way := Way{west, by, east}
			for i := range 100 {
				require.Greater(t, Km(way.At(way.Km()*float64(i)/100), tt.middle), tt.radius)
			}
		})
	}
}
