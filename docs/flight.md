# Where the pigeon is

```tree
Legend: ① must read
A flight: worked out from the letter, its pigeon and the clock each time someone asks http#"GET /flights/{id}"
├── 1. Find the letter and its pigeon
│   └── No such letter → not found http#404
├── 2. Measure the way .............. on the great circle, by the point that misses a storm where it has one
├── 3. Look at the clock ............ nothing ticks
│   ├── Time is left → in the air, as far as its speed has taken it state#flying #`state, flown := Flying`
│   └── No time is left → at the other end state#landed #`if !now.Before(lands)`
└── 4. ① Say what anyone may know ... where it is, who it flies between, when it lands
```

The same letter, pigeon and time always give the same flight. That's what makes it easy to test, and a restart loses nothing.

## Find the letter and its pigeon

`flights/show.go#Show`, with the `GetFlight` query in `db/queries.sql`.

## Measure the way

`sky/way.go#Way` is the whole way, in one piece or in two. `sky/route.go#Km` measures a piece, and `sky/route.go#Along` finds the point a part of the way along. Both work from `sky/route.go#angle`. On a flat map the way bends; on the earth it's straight.

## Look at the clock

`flights/flight.go#Of`. The second it lands counts as landed.

## Say what anyone may know

`flights/flight.go#Flight` is the whole answer, and homing gets it while the pigeon is still in the air. `flights/flight.go#Stop` is one end of it.
