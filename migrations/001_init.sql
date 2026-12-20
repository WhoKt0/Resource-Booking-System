BEGIN;

CREATE TABLE IF NOT EXISTS resources (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name VARCHAR(120) NOT NULL CHECK (length(trim(name)) > 0),
  type TEXT NOT NULL CHECK (type IN ('room', 'equipment', 'workspace')),
  description VARCHAR(1000) NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS bookings (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  resource_id BIGINT NOT NULL REFERENCES resources(id) ON DELETE RESTRICT,
  user_name VARCHAR(120) NOT NULL CHECK (length(trim(user_name)) > 0),
  start_time TIMESTAMPTZ NOT NULL,
  end_time TIMESTAMPTZ NOT NULL,
  CONSTRAINT valid_interval CHECK (start_time < end_time),
  CONSTRAINT no_overlap EXCLUDE USING gist (
      int8range(resource_id, resource_id, '[]') WITH &&,
      tstzrange(start_time, end_time, '[)') WITH &&
  )
);

CREATE INDEX IF NOT EXISTS bookings_resource_idx ON bookings(resource_id);
COMMIT;
