package letters

import (
	"context"
	"time"

	"github.com/Ouzx/loft/db"
	"github.com/Ouzx/loft/sky"
)

// detour is the point a letter flies by to miss a storm, or nothing when the way is clear. It's chosen
// once, as the letter leaves: a storm that comes up later must not move a pigeon already in the air.
func detour(ctx context.Context, q *db.Queries, in letter, now time.Time) (lat, lon *float64, err error) {
	from, err := q.GetCity(ctx, in.From.City)
	if err != nil {
		return nil, nil, err
	}
	to, err := q.GetCity(ctx, in.To.City)
	if err != nil {
		return nil, nil, err
	}
	raging, err := q.ListStorms(ctx, now)
	if err != nil {
		return nil, nil, err
	}
	a, b := sky.Point{Lat: from.Lat, Lon: from.Lon}, sky.Point{Lat: to.Lat, Lon: to.Lon}
	for _, storm := range raging {
		if by, needed := sky.Around(a, b, sky.Point{Lat: storm.Lat, Lon: storm.Lon}, storm.RadiusKm); needed {
			return &by.Lat, &by.Lon, nil
		}
	}
	return nil, nil, nil
}
