// Package sky knows the shape of the earth, and nothing about pigeons.
package sky

import "math"

// earthKm is the earth's mean radius.
const earthKm = 6371.0088

// Point is a place on the earth, in degrees.
type Point struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

// Route is the shortest way between two points: a piece of the great circle through both.
type Route struct {
	From, To Point
	Km       float64
	angle    float64 // from end to end, as seen from the middle of the earth
}

// Between is the route from one point to another, measured with the haversine formula.
func Between(from, to Point) Route {
	whole := angle(from, to)
	return Route{From: from, To: to, Km: earthKm * whole, angle: whole}
}

// At is the point that many km along the route. It never goes past either end.
func (r Route) At(km float64) Point {
	switch {
	case km <= 0:
		return r.From
	case km >= r.Km:
		return r.To
	}
	// How much of each end is in the point between them.
	gone := km / earthKm
	ofA := math.Sin(r.angle-gone) / math.Sin(r.angle)
	ofB := math.Sin(gone) / math.Sin(r.angle)

	aLat, aLon, bLat, bLon := rad(r.From.Lat), rad(r.From.Lon), rad(r.To.Lat), rad(r.To.Lon)
	x := ofA*math.Cos(aLat)*math.Cos(aLon) + ofB*math.Cos(bLat)*math.Cos(bLon)
	y := ofA*math.Cos(aLat)*math.Sin(aLon) + ofB*math.Cos(bLat)*math.Sin(bLon)
	z := ofA*math.Sin(aLat) + ofB*math.Sin(bLat)
	return Point{Lat: deg(math.Atan2(z, math.Hypot(x, y))), Lon: deg(math.Atan2(y, x))}
}

// angle is how far apart two points are as seen from the middle of the earth, in radians.
func angle(a, b Point) float64 {
	up := math.Sin(rad(b.Lat-a.Lat) / 2)
	over := math.Sin(rad(b.Lon-a.Lon) / 2)
	h := up*up + math.Cos(rad(a.Lat))*math.Cos(rad(b.Lat))*over*over
	return 2 * math.Asin(math.Sqrt(min(h, 1)))
}

func rad(deg float64) float64 { return deg * math.Pi / 180 }
func deg(rad float64) float64 { return rad * 180 / math.Pi }
