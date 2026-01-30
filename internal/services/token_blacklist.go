// Package services provides business logic services.
package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/rs/zerolog"

	"github.com/datasync/pkg/config"
)

// TokenBlacklist handles token invalidation using Redis/Dragonfly.
type TokenBlacklist struct {
	client *redis.Client
	logger zerolog.Logger
}

// NewTokenBlacklist creates a new token blacklist service.
func NewTokenBlacklist(cfg *config.Config, logger zerolog.Logger) (*TokenBlacklist, error) {
	// Parse Dragonfly URL
	client := redis.NewClient(&redis.Options{
		Addr:         cfg.Cache.DragonflyURL,
		Password:     "", // Dragonfly default has no password
		DB:           0,  // Use default DB
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
		MinIdleConns: 2,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Dragonfly: %w", err)
	}

	logger.Info().Str("addr", cfg.Cache.DragonflyURL).Msg("Connected to Dragonfly for token blacklist")

	return &TokenBlacklist{
		client: client,
		logger: logger.With().Str("component", "token_blacklist").Logger(),
	}, nil
}

// BlacklistToken adds a token to the blacklist.
// The token is hashed before storage for security.
// TTL is set to match the token's expiration time.
func (b *TokenBlacklist) BlacklistToken(ctx context.Context, token string, expiresAt time.Time) error {
	if ctx == nil {
		ctx = context.Background()
	}

	tokenHash := b.hashToken(token)
	key := fmt.Sprintf("blacklist:%s", tokenHash)

	// Calculate TTL - add 1 minute buffer to ensure token is blacklisted until after expiry
	ttl := time.Until(expiresAt) + time.Minute
	if ttl < 0 {
		// Token already expired, no need to blacklist
		b.logger.Debug().Str("token_hash", tokenHash).Msg("Token already expired, skipping blacklist")
		return nil
	}

	err := b.client.Set(ctx, key, "1", ttl).Err()
	if err != nil {
		b.logger.Error().Err(err).Str("token_hash", tokenHash).Msg("Failed to blacklist token")
		return fmt.Errorf("failed to blacklist token: %w", err)
	}

	b.logger.Info().
		Str("token_hash", tokenHash).
		Dur("ttl", ttl).
		Time("expires_at", expiresAt).
		Msg("Token blacklisted")

	return nil
}

// IsBlacklisted checks if a token is in the blacklist.
func (b *TokenBlacklist) IsBlacklisted(ctx context.Context, token string) (bool, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	tokenHash := b.hashToken(token)
	key := fmt.Sprintf("blacklist:%s", tokenHash)

	exists, err := b.client.Exists(ctx, key).Result()
	if err != nil {
		b.logger.Error().Err(err).Str("token_hash", tokenHash).Msg("Failed to check blacklist")
		return false, fmt.Errorf("failed to check blacklist: %w", err)
	}

	isBlacklisted := exists > 0

	if isBlacklisted {
		b.logger.Debug().Str("token_hash", tokenHash).Msg("Token is blacklisted")
	}

	return isBlacklisted, nil
}

// BlacklistTokenByJTI adds a token to the blacklist using its JTI (JWT ID).
// This is more efficient as it doesn't require the full token string.
func (b *TokenBlacklist) BlacklistTokenByJTI(ctx context.Context, jti string, expiresAt time.Time) error {
	if ctx == nil {
		ctx = context.Background()
	}

	key := fmt.Sprintf("blacklist:jti:%s", jti)

	// Calculate TTL - add 1 minute buffer
	ttl := time.Until(expiresAt) + time.Minute
	if ttl < 0 {
		b.logger.Debug().Str("jti", jti).Msg("Token already expired, skipping blacklist")
		return nil
	}

	err := b.client.Set(ctx, key, "1", ttl).Err()
	if err != nil {
		b.logger.Error().Err(err).Str("jti", jti).Msg("Failed to blacklist token by JTI")
		return fmt.Errorf("failed to blacklist token: %w", err)
	}

	b.logger.Info().
		Str("jti", jti).
		Dur("ttl", ttl).
		Time("expires_at", expiresAt).
		Msg("Token blacklisted by JTI")

	return nil
}

// IsBlacklistedByJTI checks if a token is blacklisted by its JTI.
func (b *TokenBlacklist) IsBlacklistedByJTI(ctx context.Context, jti string) (bool, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	key := fmt.Sprintf("blacklist:jti:%s", jti)

	exists, err := b.client.Exists(ctx, key).Result()
	if err != nil {
		b.logger.Error().Err(err).Str("jti", jti).Msg("Failed to check blacklist by JTI")
		return false, fmt.Errorf("failed to check blacklist: %w", err)
	}

	isBlacklisted := exists > 0

	if isBlacklisted {
		b.logger.Debug().Str("jti", jti).Msg("Token is blacklisted (by JTI)")
	}

	return isBlacklisted, nil
}

// Close closes the Redis client connection.
func (b *TokenBlacklist) Close() error {
	return b.client.Close()
}

// hashToken creates a SHA-256 hash of the token for secure storage.
// We hash tokens to avoid storing the actual token string in Redis.
func (b *TokenBlacklist) hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
