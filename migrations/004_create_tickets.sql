-- +migrate Up
CREATE TABLE tickets (
    ticket_id SERIAL PRIMARY KEY,
    passenger_name VARCHAR(255) NOT NULL,
    passenger_age INTEGER NOT NULL,
    passenger_aadhar_id VARCHAR(20) NOT NULL,
    ticket_price DECIMAL(10,2) NOT NULL,
    seat_number INTEGER NOT NULL
);

-- +migrate Down
DROP TABLE tickets;