package flights

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/Ouzx/loft/db"
	"github.com/Ouzx/loft/web"
)

// Show answers GET /flights/{id}.
func Show(store *sql.DB, now func() time.Time) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		row, err := db.New(store).GetFlight(r.Context(), chi.URLParam(r, "id"))
		if errors.Is(err, sql.ErrNoRows) {
			web.Refuse(w, http.StatusNotFound, "No pigeon has carried a letter by that name.")
			return
		}
		if err != nil {
			web.Fail(w, r, err)
			return
		}
		web.Reply(w, http.StatusOK, Of(row, now()))
	}
}
