package sky

import "math"

// Way is a flight in straight pieces: from the first point to the last, by the ones between.
type Way []Point

// Km is how long the whole way is.
func (w Way) Km() float64 {
	var km float64
	for i := range len(w) - 1 {
		km += Km(w[i], w[i+1])
	}
	return km
}

// At is the point that many km along the way.
func (w Way) At(km float64) Point {
	for i := range len(w) - 1 {
		piece := Km(w[i], w[i+1])
		if km <= piece {
			return Along(w[i], w[i+1], km/piece)
		}
		km -= piece
	}
	return w[len(w)-1]
}

const (
	looks = 200 // how many places on a way are measured to find the one nearest a storm
	berth = 1.5 // how far from its middle to pass, in times its radius
)

// Around is a point to fly by so that the way from a to b misses a storm. There is none when the way
// misses it already, or when one end lies inside it: no pigeon can fly around its own city.
func Around(a, b, middle Point, radius float64) (by Point, needed bool) {
	if Km(a, middle) <= radius || Km(b, middle) <= radius {
		return Point{}, false
	}
	nearest, gap := a, math.Inf(1)
	for i := range looks + 1 {
		p := Along(a, b, float64(i)/looks)
		if km := Km(p, middle); km < gap {
			nearest, gap = p, km
		}
	}
	if gap >= radius {
		return Point{}, false
	}
	// Step sideways off the way, to the side the storm's middle isn't on.
	side := cross(vector(a), vector(b))
	away := (berth*radius - gap) / earthKm
	if dot(side, vector(middle)) > 0 {
		away = -away
	}
	from, long := vector(nearest), math.Sqrt(dot(side, side))
	var to [3]float64
	for i := range to {
		to[i] = from[i]*math.Cos(away) + side[i]/long*math.Sin(away)
	}
	return Point{Lat: deg(math.Atan2(to[2], math.Hypot(to[0], to[1]))), Lon: deg(math.Atan2(to[1], to[0]))}, true
}

// vector points from the middle of the earth to a place on it.
func vector(p Point) [3]float64 {
	lat, lon := rad(p.Lat), rad(p.Lon)
	return [3]float64{math.Cos(lat) * math.Cos(lon), math.Cos(lat) * math.Sin(lon), math.Sin(lat)}
}

func dot(a, b [3]float64) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

func cross(a, b [3]float64) [3]float64 {
	return [3]float64{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}
