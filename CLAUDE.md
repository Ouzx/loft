# loft

A Go server: chi for routes, SQLite through sqlc, slog for logs. One folder a feature.

- Before a commit: `make lint test build`. After a change to `db/queries.sql` or `db/migrations/`: `make generate`.
- A migration that is on main never changes. Add a new one.
- Take the time from the clock you are given, never from `time.Now`.
- The flows under docs/ are tree docs: read the ones that name a file before changing it, write them through treefy's verbs in the same change, and run `treefy review` before committing.
