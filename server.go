package main

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/Ouzx/loft/db"
	"github.com/Ouzx/loft/flights"
	"github.com/Ouzx/loft/letters"
	"github.com/Ouzx/loft/storms"
	"github.com/Ouzx/loft/web"
)

// routes is every way into the loft.
func routes(store *sql.DB, now func() time.Time) http.Handler {
	r := chi.NewRouter()
	r.Use(web.Log, middleware.Recoverer)
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		web.Refuse(w, http.StatusNotFound, "There is nothing here but feathers.")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		web.Refuse(w, http.StatusMethodNotAllowed, "That isn't something you can do here.")
	})

	r.Get("/cities", web.List(db.New(store).ListCities))
	r.Get("/pigeons", web.List(db.New(store).ListPigeons))
	r.Post("/letters", letters.Send(store, now))
	r.Get("/letters/{id}", letters.Read(store, now))
	r.Get("/flights/{id}", flights.Show(store, now))
	r.Get("/storms", storms.List(store, now))
	r.Post("/storms", storms.Report(store, now))
	return r
}
