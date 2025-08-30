package controllers

import (
	"encoding/json"
	"flight-booking/internal/models"
	"flight-booking/internal/services"
	"net/http"
	"time"
)

type FlightController struct {
	svc *services.FlightService
}

func NewFlightController(svc *services.FlightService) *FlightController {
	return &FlightController{svc: svc}
}

func (c *FlightController) AddFlight(w http.ResponseWriter, r *http.Request) {
	var flight models.Flight
	if err := json.NewDecoder(r.Body).Decode(&flight); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := c.svc.AddFlight(r.Context(), flight); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (c *FlightController) SearchFlights(w http.ResponseWriter, r *http.Request) {
	fromCity := r.URL.Query().Get("from_city")
	toCity := r.URL.Query().Get("to_city")
	flightDate := r.URL.Query().Get("flight_date")
	sortBy := r.URL.Query().Get("sort_by")

	flights, err := c.svc.SearchFlights(r.Context(), fromCity, toCity, flightDate, sortBy)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(flights)
}

func (c *FlightController) GetFlightDetails(w http.ResponseWriter, r *http.Request) {
	flightID := r.URL.Query().Get("flight_id")
	fromCity := r.URL.Query().Get("from_city")
	toCity := r.URL.Query().Get("to_city")
	departureTime, _ := time.Parse(time.RFC3339, r.URL.Query().Get("time_of_departure"))

	flight, err := c.svc.GetFlightDetails(r.Context(), flightID, fromCity, toCity, departureTime)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(flight)
}
