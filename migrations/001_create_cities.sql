-- +migrate Up
CREATE TABLE cities (
    city_id SERIAL PRIMARY KEY,
    city_name VARCHAR(100) NOT NULL
);

INSERT INTO cities (city_name) VALUES
('Delhi'), ('Mumbai'), ('Bangalore'), ('Chennai'), ('Kolkata');

-- +migrate Down
DROP TABLE cities;