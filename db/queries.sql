-- name: ListCities :many
SELECT * FROM cities ORDER BY name;

-- name: GetCity :one
SELECT * FROM cities WHERE name = ?;

-- name: ListPigeons :many
SELECT * FROM pigeons ORDER BY name;

-- name: GetFlight :one
SELECT sqlc.embed(letters), sqlc.embed(pigeons),
  start.lat AS from_lat, start.lon AS from_lon, finish.lat AS to_lat, finish.lon AS to_lon
FROM letters
JOIN pigeons ON pigeons.name = letters.pigeon
JOIN cities AS start ON start.name = letters.from_city
JOIN cities AS finish ON finish.name = letters.to_city
WHERE letters.id = ?;

-- name: ListPigeonsByRest :many
-- The one whose last letter left longest ago comes first, and before it the ones that never flew.
SELECT pigeons.name FROM pigeons
LEFT JOIN letters ON letters.pigeon = pigeons.name
GROUP BY pigeons.name
ORDER BY max(letters."left") NULLS FIRST, pigeons.name;

-- name: AddLetter :exec
INSERT INTO letters (id, from_name, from_city, to_name, to_city, words, pigeon, "left", via_lat, via_lon)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetLastFlight :one
SELECT sqlc.embed(letters), sqlc.embed(pigeons),
  start.lat AS from_lat, start.lon AS from_lon, finish.lat AS to_lat, finish.lon AS to_lon
FROM letters
JOIN pigeons ON pigeons.name = letters.pigeon
JOIN cities AS start ON start.name = letters.from_city
JOIN cities AS finish ON finish.name = letters.to_city
WHERE letters.pigeon = ?
ORDER BY letters."left" DESC
LIMIT 1;

-- name: LastLeft :one
SELECT "left" FROM letters ORDER BY "left" DESC LIMIT 1;

-- name: ReportStorm :exec
-- A storm that moves, grows or stays longer is reported again under its name.
INSERT INTO storms (name, lat, lon, radius_km, until)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT (name) DO UPDATE SET
  lat = excluded.lat, lon = excluded.lon, radius_km = excluded.radius_km, until = excluded.until;

-- name: ListStorms :many
-- The ones that still rage, the biggest first.
SELECT * FROM storms WHERE until > ? ORDER BY radius_km DESC, name;
