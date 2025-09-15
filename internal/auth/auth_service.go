package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"go-otp-auth/internal/config"
	"go-otp-auth/internal/user"
	"go-otp-auth/pkg/utils"

	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
)

// ... (Errors and constants are the same) ...
var (
	ErrInvalidOTP      = errors.New("invalid OTP")
	ErrUserNotFound    = errors.New("user not found")
	ErrTooManyRequests = errors.New("too many requests")
)

const (
	rateLimitPeriod  = 10 * time.Minute
	rateLimitRequest = 3
)

type Service struct {
	userRepo *user.Repository
	redis    *redis.Client
	cfg      *config.Config
}

func NewService(userRepo *user.Repository, redis *redis.Client, cfg *config.Config) *Service {
	return &Service{userRepo: userRepo, redis: redis, cfg: cfg}
}

func (s *Service) checkRateLimit(ctx context.Context, phoneNumber string) error {
	key := "rate_limit:" + phoneNumber
	count, err := s.redis.Incr(ctx, key).Result()
	if err != nil {
		return fmt.Errorf("failed to increment rate limit counter: %w", err)
	}
	if count == 1 {
		s.redis.Expire(ctx, key, rateLimitPeriod)
	}
	if count > rateLimitRequest {
		return ErrTooManyRequests
	}
	return nil
}

// RequestOTP now stores a HASH of the OTP.
func (s *Service) RequestOTP(ctx context.Context, phoneNumber string) error {
	if err := s.checkRateLimit(ctx, phoneNumber); err != nil {
		return err
	}

	otp, err := utils.GenerateOTP()
	if err != nil {
		return fmt.Errorf("failed to generate OTP: %w", err)
	}

	// --- HASH THE OTP BEFORE STORING ---
	otpHash := utils.HashOTP(otp, s.cfg.JWTSecret) // Re-using JWT secret for HMAC key

	redisKey := "otp:" + phoneNumber
	// Store the hash, not the plain OTP
	err = s.redis.Set(ctx, redisKey, otpHash, 2*time.Minute).Err()
	if err != nil {
		return fmt.Errorf("failed to store OTP in redis: %w", err)
	}

	// We still log the plain OTP for testing purposes.
	log.Printf("OTP for %s: %s\n", phoneNumber, otp)
	return nil
}

// VerifyOTP now compares HASHES.
func (s *Service) VerifyOTP(ctx context.Context, phoneNumber, otp string) (*user.User, string, error) {
	redisKey := "otp:" + phoneNumber
	storedHash, err := s.redis.Get(ctx, redisKey).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, "", ErrInvalidOTP
		}
		return nil, "", fmt.Errorf("failed to get OTP from redis: %w", err)
	}

	// --- HASH THE USER-PROVIDED OTP AND COMPARE ---
	// Use the same secret to hash the incoming OTP.
	incomingHash := utils.HashOTP(otp, s.cfg.JWTSecret)

	// Compare the generated hash with the one from Redis.
	if incomingHash != storedHash {
		return nil, "", ErrInvalidOTP
	}
	// --- END OF HASH COMPARISON ---

	s.redis.Del(ctx, redisKey)

	currentUser, err := s.userRepo.FindByPhone(ctx, phoneNumber)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			currentUser, err = s.userRepo.Create(ctx, phoneNumber)
			if err != nil {
				return nil, "", fmt.Errorf("failed to create user: %w", err)
			}
		} else {
			return nil, "", fmt.Errorf("failed to find user: %w", err)
		}
	}

	tokenString, err := s.generateJWT(currentUser)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate token: %w", err)
	}

	return currentUser, tokenString, nil
}

func (s *Service) generateJWT(u *user.User) (string, error) {
	claims := jwt.MapClaims{
		"sub":   u.ID,
		"phone": u.PhoneNumber,
		"iat":   time.Now().Unix(),
		"exp":   time.Now().Add(time.Hour * 24).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.JWTSecret))
}
