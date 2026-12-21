package clock

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSpeed(t *testing.T) {
	tests := map[string]struct {
		want float64
		ok   bool
	}{
		"1": {1, true}, "0.5": {0.5, true}, "3600": {3600, true},
		"": {}, "0": {}, "-2": {}, "NaN": {}, "Inf": {}, "fast": {},
	}
	for text, tt := range tests {
		t.Run(text, func(t *testing.T) {
			got, err := Speed(text)
			require.Equal(t, tt.ok, err == nil)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestFast(t *testing.T) {
	wall := time.Date(2026, time.December, 21, 10, 0, 0, 0, time.UTC)
	start := wall.Add(48 * time.Hour) // the last run got ahead of the wall
	now := Fast(start, 60, func() time.Time { return wall })
	require.Equal(t, start, now())

	wall = wall.Add(time.Minute)
	require.Equal(t, start.Add(time.Hour), now())
}
