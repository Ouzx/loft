package sky

import (
	"math"
	"time"
)

const (
	day = 24 * time.Hour
	// horizon is where the sun's middle is when its top edge sets, in degrees: the air bends its light.
	horizon = -0.833
)

// Noon is the solar noon nearest to t over a point: when the sun stands highest there.
func Noon(p Point, t time.Time) time.Time {
	// The sun is over Greenwich at twelve, and four minutes later over the next degree west.
	noon := t.UTC().Truncate(day).Add(day/2 - time.Duration(p.Lon*4*float64(time.Minute)))
	switch off := t.Sub(noon); {
	case off >= day/2:
		return noon.Add(day)
	case off < -day/2:
		return noon.Add(-day)
	}
	return noon
}

// HalfDay is how long the sun stays up after a solar noon, or was up before it.
// It is 0 where the sun doesn't rise that day, and 12 hours where it doesn't set.
func HalfDay(p Point, noon time.Time) time.Duration {
	// How far north the sun stands: the earth leans 23.44°, most of all ten days before the year ends.
	north := rad(-23.44 * math.Cos(2*math.Pi*float64(noon.YearDay()+10)/365))
	lat := rad(p.Lat)
	turn := (math.Sin(rad(horizon)) - math.Sin(lat)*math.Sin(north)) / (math.Cos(lat) * math.Cos(north))
	// Past 1 the sun never comes up to the horizon, and past -1 it never goes down to it.
	turn = max(-1, min(turn, 1))
	return time.Duration(math.Acos(turn) / math.Pi * float64(day/2))
}
