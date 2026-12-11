-- name: ListCities :many
SELECT * FROM cities ORDER BY name;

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
