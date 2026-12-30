package flights

import (
	"time"

	"github.com/Ouzx/loft/sky"
)

// glance is how often a pigeon looks up at the sky.
const glance = 15 * time.Minute

// Roost is where a pigeon sleeps, and when it flies on.
type Roost struct {
	At    sky.Point `json:"at"`
	Until time.Time `json:"until"`
}

// journey is a whole flight, nights included, and where the pigeon is on it now.
type journey struct {
	lands time.Time
	flown float64 // km
	roost *Roost  // nil unless it's asleep now
}

// fly goes the whole way from when the letter left, a glance at a time. The sky depends on where
// the pigeon is by then, so there is no shortcut to the end.
func fly(route sky.Route, kmh float64, left, now time.Time) journey {
	var j journey
	t, km := left, 0.0
	for km < route.Km {
		at := route.At(km)
		if dawn, asleep := sleep(at, t); asleep {
			if !now.Before(t) && now.Before(dawn) {
				j.roost = &Roost{At: at, Until: dawn}
			}
			t = dawn
			continue
		}
		took, next := glance, km+kmh*glance.Hours()
		if next >= route.Km {
			took, next = hours((route.Km-km)/kmh), route.Km
		}
		if !now.Before(t) {
			j.flown = min(km+now.Sub(t).Hours()*kmh, next)
		}
		t, km = t.Add(took), next
	}
	j.lands = t.Round(time.Second)
	return j
}

// sleep says whether a pigeon sleeps at a point and a time, and when dawn wakes it.
func sleep(at sky.Point, t time.Time) (dawn time.Time, asleep bool) {
	noon := sky.Noon(at, t)
	half := sky.HalfDay(at, noon)
	fromNoon := t.Sub(noon)
	switch {
	case half >= 12*time.Hour: // midnight sun: no dusk to stop for
		return t, false
	case half <= 0: // polar night: it flies by the moon, or it would never arrive
		return t, false
	case fromNoon.Abs() > half: // night
		if fromNoon > 0 {
			noon = noon.Add(24 * time.Hour) // past dusk, so the next dawn is tomorrow's
		}
		return noon.Add(-sky.HalfDay(at, noon)), true
	default: // day
		return t, false
	}
}
