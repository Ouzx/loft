// Package storms keeps track of the weather a pigeon would rather not meet.
package storms

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/Ouzx/loft/db"
	"github.com/Ouzx/loft/web"
)

// Report answers POST /storms. Letters that leave from now on fly around it; the ones in the air
// keep the way they left on.
func Report(store *sql.DB, now func() time.Time) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var storm db.Storm
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&storm); err != nil {
			web.Refuse(w, http.StatusBadRequest, "That isn't a storm this loft can read.")
			return
		}
		if why := problem(storm, now()); why != "" {
			web.Refuse(w, http.StatusUnprocessableEntity, why)
			return
		}
		storm.Until = storm.Until.UTC().Truncate(time.Second)
		if err := db.New(store).ReportStorm(r.Context(), db.ReportStormParams(storm)); err != nil {
			web.Fail(w, r, err)
			return
		}
		web.Reply(w, http.StatusCreated, storm)
	}
}

// List answers GET /storms with the ones that still rage.
func List(store *sql.DB, now func() time.Time) http.HandlerFunc {
	return web.List(func(ctx context.Context) ([]db.Storm, error) {
		return db.New(store).ListStorms(ctx, now().UTC())
	})
}

// problem is what's wrong with a storm, in a sentence, or nothing.
func problem(s db.Storm, now time.Time) string {
	switch {
	case strings.TrimSpace(s.Name) == "":
		return "A storm needs a name."
	case s.Lat < -90 || s.Lat > 90 || s.Lon < -180 || s.Lon > 180:
		return "That storm isn't on this planet."
	case s.RadiusKm < 1 || s.RadiusKm > 1000:
		return "A storm is 1 to 1000 km from its middle to its edge."
	case !s.Until.After(now):
		return "That storm has already blown over."
	}
	return ""
}
