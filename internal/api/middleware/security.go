package middleware

import (
	"github.com/gofiber/fiber/v2"
)

// SecurityHeaders adds security headers to all responses.
func SecurityHeaders() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Prevent MIME type sniffing
		c.Set("X-Content-Type-Options", "nosniff")

		// Prevent clickjacking
		c.Set("X-Frame-Options", "DENY")

		// XSS Protection (legacy browsers)
		c.Set("X-XSS-Protection", "1; mode=block")

		// Referrer Policy
		c.Set("Referrer-Policy", "strict-origin-when-cross-origin")

		// Content Security Policy (adjust as needed)
		c.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; frame-ancestors 'none'")

		// Permissions Policy (formerly Feature Policy)
		c.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")

		return c.Next()
	}
}

// SecureConfig validates critical security configuration.
// Returns an error if production deployment has insecure defaults.
func SecureConfig(secretKey, encryptionKey string, corsOrigins []string, environment string) error {
	if environment == "production" {
		// Check for default JWT secret
		if secretKey == "your-super-secret-key-change-in-production" {
			return fiber.NewError(fiber.StatusInternalServerError,
				"SECURITY: Default JWT secret detected in production. Update auth.secret_key")
		}

		// Check for default encryption key
		if encryptionKey == "32-byte-encryption-key-here!!" {
			return fiber.NewError(fiber.StatusInternalServerError,
				"SECURITY: Default encryption key detected in production. Update encryption.key")
		}

		// Check for wildcard CORS
		for _, origin := range corsOrigins {
			if origin == "*" {
				return fiber.NewError(fiber.StatusInternalServerError,
					"SECURITY: Wildcard CORS not allowed in production. Configure specific origins")
			}
		}
	}

	return nil
}
