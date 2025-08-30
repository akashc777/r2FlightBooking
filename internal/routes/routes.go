package routes

import (
	"flight-booking/internal/controllers"
	"flight-booking/internal/middleware"
	"flight-booking/internal/opensearch"
	"flight-booking/internal/services"

	"github.com/go-chi/chi/v5"
	"github.com/go-redis/redis/v8"
	"github.com/jmoiron/sqlx"
)

func SetupRoutes(r *chi.Mux, db *sqlx.DB, os *opensearch.Client, redis *redis.Client, jwtSecret string) {
	flightService := services.NewFlightService(db, os, redis)
	userService := services.NewUserService(db, redis)
	bookingService := services.NewBookingService(db, os, redis)

	flightCtrl := controllers.NewFlightController(flightService)
	userCtrl := controllers.NewUserController(userService, jwtSecret)
	bookingCtrl := controllers.NewBookingController(bookingService)

	r.Post("/flight/addFlight", flightCtrl.AddFlight)
	r.Get("/flight/search", flightCtrl.SearchFlights)
	r.Get("/flight/details", flightCtrl.GetFlightDetails)
	r.Post("/user/create", userCtrl.CreateUser)
	r.Post("/user/login", userCtrl.LoginUser)
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(jwtSecret))
		r.Post("/flight/book", bookingCtrl.BookFlight)
	})
}
