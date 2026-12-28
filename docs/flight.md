# Where the pigeon is

```tree
Legend: ① must read
A flight: worked out from the letter, its pigeon and the clock each time someone asks http#"GET /flights/{id}"
├── 1. Find the letter and its pigeon
│   └── No such letter → not found http#404
├── 2. Measure the way ............... on the great circle, the shortest way round the earth
├── 3. Fly the way, nights and all ... a quarter of an hour at a time
│   └── Does it sleep here? ... the sun decides, where the pigeon is by then
│       ├── Day → it flies on #`default:`
│       ├── Night → it sleeps where it is until dawn #`case fromNoon.Abs() > half`
│       ├── Midnight sun → it flies on, there is no dusk to stop for #`case half >= 12*time.Hour`
│       └── Polar night → it flies on, by the moon, or it would never arrive #`case half <= 0`
├── 4. Look at the clock ............. nothing ticks
│   ├── Time is left → in the air, as far as its speed has taken it state#flying #`state, flown := Flying`
│   ├── It's asleep → on its roost until dawn state#roosting #`if trip.roost != nil`
│   └── No time is left → at the other end state#landed #`if !now.Before(trip.lands)`
└── 5. ① Say what anyone may know .... where it is or where it sleeps, who it flies between, when it lands
```

The same letter, pigeon and time always give the same flight. That's what makes it easy to test, and a restart loses nothing.

## Find the letter and its pigeon

`flights/show.go#Show`, with the `GetFlight` query in `db/queries.sql`.

## Measure the way

`sky/route.go#Between` measures it once, and `sky/route.go#At` finds the point some km along, never past either end. On a flat map the way bends; on the earth it's straight.

## Fly the way, nights and all

`flights/night.go#fly` walks the route from the start each time, since the sky depends on where the pigeon is by then. The nights are in the landing time from the first answer. A pigeon looks up every `flights/night.go#glance`, so it can fly a few minutes into the dusk.

## Does it sleep here?

`flights/night.go#sleep` compares the time with the nearest solar noon, from `sky/sun.go#Noon`, and with how long the sun stays up around it, from `sky/sun.go#HalfDay`. No tables and no lookups: the date and the place are enough.

## Look at the clock

`flights/flight.go#Of`. The second it lands counts as landed. The three states are at the top of `flights/flight.go`, and homing knows them by these names.

## Say what anyone may know

`flights/flight.go#Flight` is the whole answer, and homing gets it while the pigeon is still in the air. `flights/flight.go#Stop` is one end of it, and `flights/night.go#Roost` is where the pigeon sleeps and when it flies on.
