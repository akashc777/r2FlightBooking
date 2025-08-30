package controllers

import (
	"encoding/json"
	"flight-booking/internal/models"
	"flight-booking/internal/services"
	"net/http"
)

type BookingController struct {
	svc *services.BookingService
}

func NewBookingController(svc *services.BookingService) *BookingController {
	return &BookingController{svc: svc}
}

func (c *BookingController) BookFlight(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value("user_id").(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		Ticket   models.Ticket `json:"ticket"`
		FlightID string        `json:"flight_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := c.svc.BookFlight(r.Context(), userID, req.Ticket, req.FlightID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}
