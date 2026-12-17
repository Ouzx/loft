# Reading a letter

```tree
Legend: ① must read
A letter is asked for http#"GET /letters/{id}"
├── No such letter → not found http#404 #`if errors.Is(err, sql.ErrNoRows)`
├── ① Its words stay shut until it lands
│   ├── Still on its way → too early, and no words http#425 #`if flight.State != flights.Landed`
│   └── Landed → the whole letter, and when it landed http#200 #`web.Reply(w, http.StatusOK`
└── Whether it landed → the flight says so ← see [[docs/flight]]
```

`letters/read.go#Read`

## Its words stay shut until it lands

No one reads a letter's words before its pigeon lands: not even homing. That is the one promise the loft makes. `letters/read.go#Read` keeps it, and `letters/read.go#opened` is the only answer that has the words in it.
