package services

import (
	"context"
	"encoding/json"
	"flight-booking/internal/cache"
	"flight-booking/internal/models"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	db    *sqlx.DB
	cache *cache.Cache
}

func NewUserService(db *sqlx.DB, redis *redis.Client) *UserService {
	return &UserService{
		db:    db,
		cache: cache.NewCache(redis),
	}
}

func (s *UserService) CreateUser(ctx context.Context, email, password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = s.db.NamedExec(`
        INSERT INTO users (user_email, user_password) 
        VALUES (:user_email, :user_password)`,
		map[string]interface{}{
			"user_email":    email,
			"user_password": string(hashedPassword),
		})
	return err
}

func (s *UserService) LoginUser(ctx context.Context, email, password string) (*models.User, error) {
	// Check L1 cache
	cacheKey := "user:" + email
	if val, ok := s.cache.GetL1(cacheKey); ok {
		return val.(*models.User), nil
	}

	// Check L2 cache
	if val, ok := s.cache.GetL2(cacheKey); ok {
		return val.(*models.User), nil
	}

	// Check Redis
	data, err := s.cache.GetRedis(ctx, cacheKey)
	if err == nil {
		var user models.User
		if err := json.Unmarshal([]byte(data), &user); err == nil {
			s.cache.SetL1(cacheKey, &user, 5*time.Minute)
			s.cache.SetL2(cacheKey, &user, 10*time.Minute)
			return &user, nil
		}
	}

	// Query Postgres
	var user models.User
	err = s.db.GetContext(ctx, &user, `SELECT * FROM users WHERE user_email = $1`, email)
	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.UserPassword), []byte(password)); err != nil {
		return nil, err
	}

	// Update caches
	s.cache.SetL1(cacheKey, &user, 5*time.Minute)
	s.cache.SetL2(cacheKey, &user, 10*time.Minute)
	s.cache.SetRedis(ctx, cacheKey, user, 30*time.Minute)
	return &user, nil
}
