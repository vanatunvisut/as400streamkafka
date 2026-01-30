// Package middleware contains HTTP middleware for the API.
package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/rs/zerolog"

	"github.com/datasync/pkg/config"
)

// RateLimitType represents different types of rate limits
type RateLimitType string

const (
	RateLimitAuth        RateLimitType = "auth"
	RateLimitAPI         RateLimitType = "api"
	RateLimitHealthCheck RateLimitType = "health"
)

// RateLimiter creates a rate limiting middleware based on the type
func RateLimiter(cfg *config.Config, logger zerolog.Logger, limitType RateLimitType) fiber.Handler {
	// If rate limiting is disabled, return a pass-through handler
	if !cfg.RateLimit.Enabled {
		return func(c *fiber.Ctx) error {
			return c.Next()
		}
	}

	var max int
	var expiration time.Duration

	// Configure limits based on type
	switch limitType {
	case RateLimitAuth:
		max = cfg.RateLimit.AuthMax
		expiration = cfg.RateLimit.AuthExpiration
	case RateLimitAPI:
		max = cfg.RateLimit.APIMax
		expiration = cfg.RateLimit.APIExpiration
	case RateLimitHealthCheck:
		max = cfg.RateLimit.HealthCheckMax
		expiration = cfg.RateLimit.APIExpiration
		// No limit for health checks if max is 0
		if max == 0 {
			return func(c *fiber.Ctx) error {
				return c.Next()
			}
		}
	default:
		max = cfg.RateLimit.APIMax
		expiration = cfg.RateLimit.APIExpiration
	}

	return limiter.New(limiter.Config{
		Max:        max,
		Expiration: expiration,
		KeyGenerator: func(c *fiber.Ctx) string {
			// Use IP address as the key for rate limiting
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			logger.Warn().
				Str("ip", c.IP()).
				Str("path", c.Path()).
				Str("method", c.Method()).
				Str("rate_limit_type", string(limitType)).
				Int("max_requests", max).
				Dur("window", expiration).
				Msg("Rate limit exceeded")

			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error":   "Rate limit exceeded. Please try again later.",
				"details": fiber.Map{
					"limit":  max,
					"window": expiration.String(),
				},
			})
		},
		SkipFailedRequests:   false, // Count failed requests
		SkipSuccessfulRequests: false, // Count successful requests
		Storage:              nil,   // Use default in-memory storage
	})
}

// AuthRateLimiter creates a rate limiter for authentication endpoints
// Default: 5 requests per minute
func AuthRateLimiter(cfg *config.Config, logger zerolog.Logger) fiber.Handler {
	return RateLimiter(cfg, logger, RateLimitAuth)
}

// APIRateLimiter creates a rate limiter for standard API endpoints
// Default: 100 requests per minute
func APIRateLimiter(cfg *config.Config, logger zerolog.Logger) fiber.Handler {
	return RateLimiter(cfg, logger, RateLimitAPI)
}

// HealthCheckRateLimiter creates a rate limiter for health check endpoints
// Default: No limit
func HealthCheckRateLimiter(cfg *config.Config, logger zerolog.Logger) fiber.Handler {
	return RateLimiter(cfg, logger, RateLimitHealthCheck)
}
