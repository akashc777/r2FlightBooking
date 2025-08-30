package models

type Ticket struct {
	TicketID          int     `json:"ticket_id" db:"ticket_id"`
	PassengerName     string  `json:"passenger_name" db:"passenger_name"`
	PassengerAge      int     `json:"passenger_age" db:"passenger_age"`
	PassengerAadharID string  `json:"passenger_aadhar_id" db:"passenger_aadhar_id"`
	TicketPrice       float64 `json:"ticket_price" db:"ticket_price"`
	SeatNumber        int     `json:"seat_number" db:"seat_number"`
}
