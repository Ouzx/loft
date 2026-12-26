CREATE TABLE storms (
  name      TEXT NOT NULL PRIMARY KEY,
  lat       REAL NOT NULL CHECK (lat BETWEEN -90 AND 90),
  lon       REAL NOT NULL CHECK (lon BETWEEN -180 AND 180),
  radius_km REAL NOT NULL CHECK (radius_km BETWEEN 1 AND 1000),
  until     DATETIME NOT NULL
);

-- The point a letter flies by to miss a storm, chosen when it leaves. Empty when it flies straight.
ALTER TABLE letters ADD COLUMN via_lat REAL;
ALTER TABLE letters ADD COLUMN via_lon REAL;
