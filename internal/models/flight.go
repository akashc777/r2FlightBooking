package models

import "time"

type Flight struct {
	AirlineID           string    `json:"airline_id" db:"airline_id"`
	FlightID            string    `json:"flight_id" db:"flight_id"`
	FlightDepartureTime time.Time `json:"flight_departure_time" db:"flight_departure_time"`
	FlightArrivalTime   time.Time `json:"flight_arrival_time" db:"flight_arrival_time"`
	FromCityID          int       `json:"from_city_id" db:"from_city_id"`
	ToCityID            int       `json:"to_city_id" db:"to_city_id"`
	HoppingCities       []int     `json:"hopping_cities" db:"hopping_cities"`
	TotalSeats          int       `json:"total_seats" db:"total_seats"`
	BookedSeats         int       `json:"booked_seats" db:"booked_seats"`
	MetaData            string    `json:"meta_data" db:"meta_data"`
	PricePerSeat        float64   `json:"price_per_seat" db:"price_per_seat"`
}
