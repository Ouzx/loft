package letters

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/Ouzx/loft/db"
	"github.com/Ouzx/loft/flights"
	"github.com/Ouzx/loft/web"
)

type opened struct {
	ID     string    `json:"id"`
	From   person    `json:"from"`
	To     person    `json:"to"`
	Words  string    `json:"words"`
	Left   time.Time `json:"left"`
	Landed time.Time `json:"landed"`
}

// Read answers GET /letters/{id}. No one reads a letter's words before its pigeon lands: not even homing.
func Read(store *sql.DB, now func() time.Time) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		row, err := db.New(store).GetFlight(r.Context(), chi.URLParam(r, "id"))
		if errors.Is(err, sql.ErrNoRows) {
			web.Refuse(w, http.StatusNotFound, "There is no letter by that name.")
			return
		}
		if err != nil {
			web.Fail(w, r, err)
			return
		}
		flight := flights.Of(row, now())
		if flight.State != flights.Landed {
			// 425 was made for TLS replays. Here it is simply the truth.
			web.Refuse(w, http.StatusTooEarly, "The pigeon is still on its way. No peeking.")
			return
		}
		letter := row.Letter
		web.Reply(w, http.StatusOK, opened{
			ID:     letter.ID,
			From:   person{letter.FromName, letter.FromCity},
			To:     person{letter.ToName, letter.ToCity},
			Words:  letter.Words,
			Left:   letter.Left,
			Landed: flight.Lands,
		})
	}
}
