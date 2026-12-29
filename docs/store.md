# The database

```tree
Legend: ① must read
The database: one SQLite file env#LOFT_DB
├── ① Bring the tables up to date ... before anyone reads them
│   ├── Migrations it hasn't had → run in order, each whole or not at all
│   └── More migrations than this loft knows → it won't open #`if done > len(files)`
├── ① The tables
│   ├── Letters ... the words, and when they left table#letters
│   ├── Pigeons ... a name, a speed, a character table#pigeons
│   ├── Cities .... a name and a place table#cities
│   └── Storms .... a name, a place, a size, an end table#storms
└── Queries ......................... written in SQL, turned into Go by sqlc
```

## Bring the tables up to date

`db/open.go#Open` does it each time the loft opens, through `db/open.go#migrate`. A migration that is on main never changes: a database that has run it won't run it again.

## Migrations it hasn't had

`db/open.go#runOne` runs the file and counts it in the same transaction. If it fails, nothing of it stays, and the loft doesn't open.

## The tables

`db/migrations/001_letters.sql` makes the first three, and SQLite checks what goes in: a speed from 60 to 90, a letter of 1 to 1000 characters, two different cities. `db/migrations/003_storms.sql` adds the storms, and to each letter the point it flies by.

## Pigeons

Eight of them, in `db/migrations/002_cities_and_pigeons.sql`.

## Cities

Forty-one of them, in `db/migrations/002_cities_and_pigeons.sql`.

## Queries

`db/queries.sql` is the source, `sqlc.yaml` the settings. `make generate` writes the Go again, and `make lint` fails when that was forgotten.
