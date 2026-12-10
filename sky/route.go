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

// Km is how far apart two points are over the ground, by the haversine formula.
func Km(a, b Point) float64 {
	return earthKm * angle(a, b)
}

// Along is the point a part of the way from a to b on their great circle: 0 is a, 1 is b.
func Along(a, b Point, part float64) Point {
	whole := angle(a, b)
	if whole == 0 {
		return a
	}
	// How much of each end is in the point between them.
	ofA := math.Sin((1-part)*whole) / math.Sin(whole)
	ofB := math.Sin(part*whole) / math.Sin(whole)

	aLat, aLon, bLat, bLon := rad(a.Lat), rad(a.Lon), rad(b.Lat), rad(b.Lon)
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
