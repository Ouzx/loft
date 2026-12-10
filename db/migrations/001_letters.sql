CREATE TABLE cities (
  name TEXT NOT NULL PRIMARY KEY,
  lat  REAL NOT NULL CHECK (lat BETWEEN -90 AND 90),
  lon  REAL NOT NULL CHECK (lon BETWEEN -180 AND 180)
);

CREATE TABLE pigeons (
  name  TEXT NOT NULL PRIMARY KEY,
  kmh   INTEGER NOT NULL CHECK (kmh BETWEEN 60 AND 90),
  trait TEXT NOT NULL
);

-- A letter keeps when it left, never where it is: that is worked out from the clock.
CREATE TABLE letters (
  id        TEXT NOT NULL PRIMARY KEY,
  from_name TEXT NOT NULL,
  from_city TEXT NOT NULL REFERENCES cities (name),
  to_name   TEXT NOT NULL,
  to_city   TEXT NOT NULL REFERENCES cities (name),
  words     TEXT NOT NULL CHECK (length(words) BETWEEN 1 AND 1000),
  pigeon    TEXT NOT NULL REFERENCES pigeons (name),
  "left"    DATETIME NOT NULL,
  CHECK (from_city <> to_city)
);

CREATE INDEX letters_by_pigeon ON letters (pigeon, "left");
