package flights

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/Ouzx/loft/sky"
)

var (
	berlin       = sky.Point{Lat: 52.52, Lon: 13.40}
	longyearbyen = sky.Point{Lat: 78.22, Lon: 15.65}
	tromso       = sky.Point{Lat: 69.65, Lon: 18.96}
)

func TestSleep(t *testing.T) {
	summer := func(h int) time.Time { return time.Date(2026, time.June, 21, h, 0, 0, 0, time.UTC) }
	winter := func(h int) time.Time { return time.Date(2026, time.December, 21, h, 0, 0, 0, time.UTC) }
	tests := map[string]struct {
		at     sky.Point
		t      time.Time
		asleep bool
		dawn   time.Time
	}{
		"day":                 {berlin, winter(11), false, winter(11)},
		"night, before dawn":  {berlin, winter(4), true, winter(7).Add(15 * time.Minute)},
		"night, after dusk":   {berlin, winter(20), true, winter(31).Add(15 * time.Minute)},
		"a short night":       {berlin, summer(23), true, summer(26).Add(42 * time.Minute)},
		"midnight sun":        {longyearbyen, summer(23), false, summer(23)},
		"polar night":         {longyearbyen, winter(23), false, winter(23)},
		"polar night at noon": {longyearbyen, winter(11), false, winter(11)},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dawn, asleep := sleep(tt.at, tt.t)
			require.Equal(t, tt.asleep, asleep)
			require.WithinDuration(t, tt.dawn, dawn, 5*time.Minute)
		})
	}
}

// With no dawn to wait for, a pigeon in the polar night goes straight through.
func TestFlyThroughThePolarNight(t *testing.T) {
	route := sky.Between(longyearbyen, tromso)
	left := time.Date(2026, time.December, 21, 18, 0, 0, 0, time.UTC)
	got := fly(route, 80, left, left.Add(6*time.Hour))
	require.InDelta(t, 480, got.flown, 0.01)
	require.Nil(t, got.roost)
	require.WithinDuration(t, left.Add(hours(route.Km/80)), got.lands, time.Second)
}

// Every flight must land: fly has no other way out of its loop.
func TestFlyAlwaysLands(t *testing.T) {
	ends := []sky.Point{berlin, longyearbyen, tromso, {Lat: -36.85, Lon: 174.76}, {Lat: 90}, {Lat: -90}}
	for month := range 12 {
		for _, hour := range []int{0, 9, 17} {
			left := time.Date(2026, time.Month(month+1), 21, hour, 0, 0, 0, time.UTC)
			for _, from := range ends {
				for _, to := range ends {
					route := sky.Between(from, to)
					got := fly(route, 60, left, left)
					require.False(t, got.lands.Before(left.Add(hours(route.Km/60)).Add(-time.Second)))
				}
			}
		}
	}
}
