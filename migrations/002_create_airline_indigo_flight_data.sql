-- +migrate Up
CREATE TABLE airline_indigo_flight_data (
    airline_id VARCHAR(50) NOT NULL,
    flight_id VARCHAR(50) PRIMARY KEY,
    flight_departure_time TIMESTAMP NOT NULL,
    flight_arrival_time TIMESTAMP NOT NULL,
    from_city_id INTEGER REFERENCES cities(city_id),
    to_city_id INTEGER REFERENCES cities(city_id),
    hopping_cities INTEGER[] DEFAULT '{}',
    total_seats INTEGER NOT NULL,
    booked_seats INTEGER DEFAULT 0,
    meta_data TEXT,
    price_per_seat DECIMAL(10,2) NOT NULL
);

-- +migrate Down
DROP TABLE airline_indigo_flight_data;