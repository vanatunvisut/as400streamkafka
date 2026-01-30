package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/datasync/internal/testutil"
)

func TestTokenBlacklist_BlacklistAndCheck(t *testing.T) {
	// Skip if Dragonfly is not available
	cfg := testutil.NewTestConfig()
	logger := testutil.NewTestLogger()

	blacklist, err := NewTokenBlacklist(cfg, logger)
	if err != nil {
		t.Skip("Dragonfly not available, skipping blacklist tests:", err)
		return
	}
	defer blacklist.Close()

	ctx := context.Background()
	token := "test.jwt.token"
	expiresAt := time.Now().Add(1 * time.Hour)

	// Token should not be blacklisted initially
	isBlacklisted, err := blacklist.IsBlacklisted(ctx, token)
	require.NoError(t, err)
	assert.False(t, isBlacklisted, "Token should not be blacklisted initially")

	// Blacklist the token
	err = blacklist.BlacklistToken(ctx, token, expiresAt)
	require.NoError(t, err)

	// Token should now be blacklisted
	isBlacklisted, err = blacklist.IsBlacklisted(ctx, token)
	require.NoError(t, err)
	assert.True(t, isBlacklisted, "Token should be blacklisted after adding to blacklist")
}

func TestTokenBlacklist_BlacklistByJTI(t *testing.T) {
	cfg := testutil.NewTestConfig()
	logger := testutil.NewTestLogger()

	blacklist, err := NewTokenBlacklist(cfg, logger)
	if err != nil {
		t.Skip("Dragonfly not available, skipping blacklist tests:", err)
		return
	}
	defer blacklist.Close()

	ctx := context.Background()
	jti := "unique-token-id-123"
	expiresAt := time.Now().Add(1 * time.Hour)

	// Token should not be blacklisted initially
	isBlacklisted, err := blacklist.IsBlacklistedByJTI(ctx, jti)
	require.NoError(t, err)
	assert.False(t, isBlacklisted, "Token should not be blacklisted initially")

	// Blacklist by JTI
	err = blacklist.BlacklistTokenByJTI(ctx, jti, expiresAt)
	require.NoError(t, err)

	// Token should now be blacklisted
	isBlacklisted, err = blacklist.IsBlacklistedByJTI(ctx, jti)
	require.NoError(t, err)
	assert.True(t, isBlacklisted, "Token should be blacklisted by JTI")
}

func TestTokenBlacklist_ExpiredToken(t *testing.T) {
	cfg := testutil.NewTestConfig()
	logger := testutil.NewTestLogger()

	blacklist, err := NewTokenBlacklist(cfg, logger)
	if err != nil {
		t.Skip("Dragonfly not available, skipping blacklist tests:", err)
		return
	}
	defer blacklist.Close()

	ctx := context.Background()
	token := "expired.jwt.token"
	expiresAt := time.Now().Add(-1 * time.Hour) // Already expired

	// Blacklisting an expired token should not error but should be a no-op
	err = blacklist.BlacklistToken(ctx, token, expiresAt)
	require.NoError(t, err)

	// Token should not be in blacklist (since it's expired)
	isBlacklisted, err := blacklist.IsBlacklisted(ctx, token)
	require.NoError(t, err)
	assert.False(t, isBlacklisted, "Expired token should not be blacklisted")
}

func TestTokenBlacklist_HashConsistency(t *testing.T) {
	cfg := testutil.NewTestConfig()
	logger := testutil.NewTestLogger()

	blacklist, err := NewTokenBlacklist(cfg, logger)
	if err != nil {
		t.Skip("Dragonfly not available, skipping blacklist tests:", err)
		return
	}
	defer blacklist.Close()

	token := "test.token.value"

	// Hash should be consistent
	hash1 := blacklist.hashToken(token)
	hash2 := blacklist.hashToken(token)

	assert.Equal(t, hash1, hash2, "Hash should be consistent for the same token")

	// Different tokens should have different hashes
	differentToken := "different.token.value"
	hash3 := blacklist.hashToken(differentToken)

	assert.NotEqual(t, hash1, hash3, "Different tokens should have different hashes")
}

func TestTokenBlacklist_NilContext(t *testing.T) {
	cfg := testutil.NewTestConfig()
	logger := testutil.NewTestLogger()

	blacklist, err := NewTokenBlacklist(cfg, logger)
	if err != nil {
		t.Skip("Dragonfly not available, skipping blacklist tests:", err)
		return
	}
	defer blacklist.Close()

	token := "test.jwt.token"
	jti := "test-jti"
	expiresAt := time.Now().Add(1 * time.Hour)

	// Should handle nil context gracefully
	err = blacklist.BlacklistToken(nil, token, expiresAt)
	require.NoError(t, err)

	err = blacklist.BlacklistTokenByJTI(nil, jti, expiresAt)
	require.NoError(t, err)

	isBlacklisted, err := blacklist.IsBlacklisted(nil, token)
	require.NoError(t, err)
	assert.True(t, isBlacklisted)

	isBlacklisted, err = blacklist.IsBlacklistedByJTI(nil, jti)
	require.NoError(t, err)
	assert.True(t, isBlacklisted)
}
