# Sending a letter

```tree
A letter is sent: it leaves at once, with a pigeon of its own http#"POST /letters"
├── 1. Read it
│   └── Not JSON, or far too big → turned away http#400
├── 2. Look for what's wrong ......................... the first thing found is the answer http#422
│   ├── A name is missing #`case strings.TrimSpace(l.From.Name)`
│   ├── A city the pigeons don't know #`case !known`
│   ├── Both ends in the same city #`case l.From.City == l.To.City`
│   ├── No words #`case strings.TrimSpace(l.Words)`
│   └── More than 1000 characters #`case length > mostWords`
├── 3. Find a free pigeon ............................ the one that has rested longest
│   ├── It never flew → it takes the letter #`if errors.Is(err, sql.ErrNoRows)`
│   ├── Its last letter has landed → it takes this one #`if flights.Of(`
│   └── Every pigeon is out → come back later http#503 #`return "", errAllOut`
├── 4. Look for storms on the way .................... [[docs/storms]]
├── 5. Keep the letter with its pigeon and its way ... in one transaction table#letters
└── 6. Answer with the flight ........................ it has just left http#201
```

## Read it

`letters/send.go#Send` takes at most 64 kB: a full letter fits, however its characters are escaped.

## Look for what's wrong

`letters/send.go#problem` answers in a sentence that homing can show as it is.

## Find a free pigeon

`letters/send.go#freePigeon` asks each pigeon's last flight whether it has landed, so nobody has to mark a pigeon as free. The way back is by train, and off the clock.

## Keep the letter with its pigeon and its way

`letters/send.go#release` picks the pigeon and the way, and keeps the letter, in the same transaction. Two letters sent at once never get the same pigeon.

## Answer with the flight

The same answer as asking for the flight later: [[docs/flight]].
