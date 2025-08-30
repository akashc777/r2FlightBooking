-- +migrate Up
CREATE TABLE bookings (
    booking_id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(user_id),
    ticket_id INTEGER REFERENCES tickets(ticket_id)
);

-- +migrate Down
DROP TABLE bookings;