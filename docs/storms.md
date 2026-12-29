# Around a storm

```tree
Storms: a letter flies around one that is on its way
├── 1. Someone reports it ............ with a name, a place, a size and an end http#"POST /storms" table#storms
│   ├── The name is known → the storm moved, grew or lasts longer, and stays one storm
│   └── It can't be right → a sentence that says why http#422
├── 2. A letter leaves ............... only the storms that still rage count
│   ├── Its way is clear → straight there #`if gap >= radius`
│   ├── A city lies in the storm → straight there, nobody flies around their own city #`if Km(a, middle) <= radius`
│   └── The storm is on the way → one point beside it, on the side its middle isn't #`away := (berth`
└── 3. The letter keeps that point ... a storm that comes up later never moves a pigeon in the air
```

## Someone reports it

`storms/storms.go#Report`. Anyone can ask for the ones that still rage: `storms/storms.go#List`.

## It can't be right

`storms/storms.go#problem`

## A letter leaves

`letters/detour.go#detour` tries the storms one by one, the biggest first, and stops at the first that is on the way. `sky/way.go#Around` finds the point.

## The storm is on the way

The point is one and a half times the storm's radius from its middle (`sky/way.go#berth`). The way is measured in `sky/way.go#looks` places, with plain vectors: `sky/way.go#vector`, `sky/way.go#dot` and `sky/way.go#cross`.

## The letter keeps that point

In `via_lat` and `via_lon` of its row, which `db/migrations/003_storms.sql` adds. So a flight is still worked out from the letter, its pigeon and the clock alone ← see [[docs/flight]].
