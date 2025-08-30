package services

import (
	"context"
	"encoding/json"
	"flight-booking/internal/cache"
	"flight-booking/internal/models"
	"flight-booking/internal/opensearch"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/jmoiron/sqlx"
)

type FlightService struct {
	db    *sqlx.DB
	os    *opensearch.Client
	cache *cache.Cache
}

func NewFlightService(db *sqlx.DB, os *opensearch.Client, redis *redis.Client) *FlightService {
	return &FlightService{
		db:    db,
		os:    os,
		cache: cache.NewCache(redis),
	}
}

func (s *FlightService) AddFlight(ctx context.Context, flight models.Flight) error {
	tx, err := s.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.NamedExec(`
        INSERT INTO airline_indigo_flight_data (
            airline_id, flight_id, flight_departure_time, flight_arrival_time, 
            from_city_id, to_city_id, hopping_cities, total_seats, booked_seats, 
            meta_data, price_per_seat
        ) VALUES (
            :airline_id, :flight_id, :flight_departure_time, :flight_arrival_time, 
            :from_city_id, :to_city_id, :hopping_cities, :total_seats, :booked_seats, 
            :meta_data, :price_per_seat
        )`, flight)
	if err != nil {
		return err
	}

	// Index in OpenSearch for all combinations
	flightCombinations := generateFlightCombinations(flight)
	for _, fc := range flightCombinations {
		body, _ := json.Marshal(fc)
		if err := s.os.Index(ctx, "flights", fc.FlightID, body); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func generateFlightCombinations(flight models.Flight) []models.Flight {
	var combinations []models.Flight
	// Direct flight
	combinations = append(combinations, flight)

	// Add hopping combinations
	for i, hop := range flight.HoppingCities {
		for j := i + 1; j <= len(flight.HoppingCities); j++ {
			f := flight
			f.FromCityID = hop
			f.ToCityID = flight.HoppingCities[j-1]
			f.HoppingCities = flight.HoppingCities[i:j]
			combinations = append(combinations, f)
		}
	}
	return combinations
}

func (s *FlightService) SearchFlights(ctx context.Context, fromCity, toCity, flightDate, sortBy string) ([]models.Flight, error) {
	query := buildSearchQuery(fromCity, toCity, flightDate, sortBy)
	data, err := s.os.Search(ctx, "flights", query)
	if err != nil {
		return nil, err
	}

	var results struct {
		Hits struct {
			Hits []struct {
				Source models.Flight `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.Unmarshal(data, &results); err != nil {
		return nil, err
	}

	var flights []models.Flight
	for _, hit := range results.Hits.Hits {
		flights = append(flights, hit.Source)
	}
	return flights, nil
}

func (s *FlightService) GetFlightDetails(ctx context.Context, flightID, fromCity, toCity string, departureTime time.Time) (*models.Flight, error) {
	// Check L2 cache
	cacheKey := flightID + fromCity + toCity + departureTime.String()
	if val, ok := s.cache.GetL2(cacheKey); ok {
		return val.(*models.Flight), nil
	}

	// Check Redis
	data, err := s.cache.GetRedis(ctx, cacheKey)
	if err == nil {
		var flight models.Flight
		if err := json.Unmarshal([]byte(data), &flight); err == nil {
			s.cache.SetL2(cacheKey, &flight, 10*time.Minute)
			return &flight, nil
		}
	}

	// Query Postgres
	var flight models.Flight
	err = s.db.GetContext(ctx, &flight, `
        SELECT * FROM airline_indigo_flight_data 
        WHERE flight_id = $1 AND from_city_id = $2 AND to_city_id = $3 
        AND flight_departure_time = $4`, flightID, fromCity, toCity, departureTime)
	if err != nil {
		return nil, err
	}

	// Update caches
	s.cache.SetL2(cacheKey, &flight, 10*time.Minute)
	s.cache.SetRedis(ctx, cacheKey, flight, 30*time.Minute)
	return &flight, nil
}

func buildSearchQuery(fromCity, toCity, flightDate, sortBy string) string {
	// Simplified query, customize based on requirements
	return `{
        "query": {
            "bool": {
                "filter": [
                    {"term": {"from_city_id": "` + fromCity + `"}},
                    {"term": {"to_city_id": "` + toCity + `"}},
                    {"range": {"flight_departure_time": {"gte": "` + flightDate + `", "lte": "` + flightDate + `"}}}
                ]
            }
        },
        "sort": [{"` + sortBy + `": "asc"}]
    }`
}
