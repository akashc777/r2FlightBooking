package models

type Booking struct {
	BookingID int `json:"booking_id" db:"booking_id"`
	UserID    int `json:"user_id" db:"user_id"`
	TicketID  int `json:"ticket_id" db:"ticket_id"`
}
