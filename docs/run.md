# Opening the loft

```tree
The loft opens: one server, one database
├── 1. Open the database ........ [[docs/store]] env#LOFT_DB
├── 2. Set the clock ............ the one the whole loft goes by env#LOFT_SPEED
│   ├── A fast clock ran before → go on from the last letter, never back #`if last.After(start)`
│   └── Not a number above 0 → the loft doesn't open
├── 3. Listen ................... to homing, and to anyone with curl env#LOFT_ADDR
│   ├── A route it knows → its feature answers
│   │   └── A plain list → all the cities, or all the pigeons http#"GET /cities" http#"GET /pigeons"
│   ├── A route it doesn't → a sentence that says so http#404 http#405
│   └── Our own mistake → the log gets the error, the caller an apology http#500
└── 4. Close on a stop signal ... the requests under way finish first
```

Every feature is handed the clock, and none asks for the time itself. A test hands them a clock of its own.

## Open the database

`main.go#run`, before anything listens.

## Set the clock

`main.go#run` asks `main.go#loftTime` for it, and `clock/clock.go#Fast` keeps it. At 3600, an hour in the air takes a second.

## Not a number above 0

`clock/clock.go#Speed`

## Listen

`server.go#routes` has every way in. `web/json.go#Log` writes a line for each request, and never its body: letters are private.

## A plain list

`web/json.go#List`

## A route it doesn't

`web/json.go#Refuse` sends every no, as `{"error": "a sentence"}`.

## Our own mistake

`web/json.go#Fail`

## Close on a stop signal

`main.go#run` gives them five seconds.
