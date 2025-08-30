package services

import (
    "context"
    "flight-booking/internal/cache"
    "flight-booking/internal/models"
    "flight-booking/internal/opensearch"
    "github.com/go-redis/redis/v8"
    "github.com/jmoiron/sqlx"
    "time"
)

type BookingService struct {
    db    *sqlx.DB
    os    *opensearch.Client
    cache *cache.Cache
}

func NewBookingService(db *sqlx.DB, os *opensearch.Client, redis *redis.Client) *BookingService {
    return &BookingService{
        db:    db,
        os:    os,
        cache: cache.NewCache(redis),
    }
}

func (s *BookingService) BookFlight(ctx context.Context, userID int, ticket models.Ticket, flightID string) error {
    // Lock seat in Redis
    seatKey := "seat:" + flightID + ":" + string(ticket.SeatNumber)
    locked, err := s.cache.redis setNX(ctx, seatKey, "locked", 2*time.Minute).Result()
    if err != nil || !locked {
        return errors.New("seat already locked or error acquiring lock")
    }
    defer s.cache.redis.Del(ctx, seatKey)

    tx, err := s.db.Beginx()
    if err != nil {
        return err
    }
    defer tx.Rollback()

    // Create ticket
    var ticketID int
    err = tx.QueryRowxContext(ctx, `
        INSERT INTO tickets (passenger_name, passenger_age, passenger_aadhar_id, ticket_price, seat_number)
        VALUES ($1, $2, $3, $4, $5) RETURNING ticket_id`,
        ticket.PassengerName, ticket.PassengerAge, ticket.PassengerAadharID, ticket.TicketPrice, ticket.SeatNumber).Scan(&ticketID)
    if err != nil {
        return err
    }

    // Create booking
    _, err = tx.ExecContext(ctx, `
        INSERT INTO bookings (user_id, ticket_id) VALUES ($1, $2)`, userID, ticketID)
    if err != nil {
        return err
    }

    // Update booked seats
    _, err = tx.ExecContext(ctx, `
        UPDATE airline_indigo_flight_data 
        SET booked_seats = booked_seats + 1 
        WHERE flight_id = $1 AND booked_seats < total_seats`, flightID)
    if err != nil {
        return err
    }

    // Update OpenSearch
    flight, err := s.GetFlightDetails(ctx, flightID, "", "", time.Now())
    if err != nil {
        return err
    }
    body, _ := json.Marshal(flight)
    if err := s.os.Index(ctx, "flights", flightID, body); err != nil {
        return err
    }

    return tx.Commit()
}