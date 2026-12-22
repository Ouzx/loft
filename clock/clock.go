// Package clock is the only place that knows what time it really is.
package clock

import (
	"fmt"
	"math"
	"strconv"
	"time"
)

// Speed reads LOFT_SPEED: how many times faster than life time runs.
func Speed(text string) (float64, error) {
	speed, err := strconv.ParseFloat(text, 64)
	if err != nil || !(speed > 0) || math.IsInf(speed, 0) {
		return 0, fmt.Errorf("LOFT_SPEED is %q, not a number above 0", text)
	}
	return speed, nil
}

// Fast is a clock that shows start now, and runs at the given speed from here on.
// real is the clock on the wall.
func Fast(start time.Time, speed float64, real func() time.Time) func() time.Time {
	opened := real()
	return func() time.Time {
		return start.Add(time.Duration(float64(real().Sub(opened)) * speed)).UTC()
	}
}
