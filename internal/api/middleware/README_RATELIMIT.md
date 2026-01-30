# Rate Limiting Implementation

## Overview

The 400Stream API implements multi-tier rate limiting to protect against abuse and ensure service availability. Rate limits are enforced per IP address using Fiber's built-in limiter middleware.

## Rate Limit Tiers

### 1. Authentication Endpoints
**Path:** `/api/v1/auth/*`
**Limit:** 5 requests per minute (default)
**Purpose:** Prevent brute force attacks on login/authentication endpoints

**Endpoints covered:**
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`
- `POST /api/v1/auth/logout`
- `GET /api/v1/auth/me`

### 2. General API Endpoints
**Path:** `/api/v1/*`
**Limit:** 100 requests per minute (default)
**Purpose:** Prevent API abuse while allowing normal usage

**Endpoints covered:**
- All source, target, mapping, CDC, and monitoring endpoints
- Dashboard and alert endpoints

### 3. Health Check Endpoint
**Path:** `/health`
**Limit:** No limit (default)
**Purpose:** Allow unrestricted health checks for monitoring systems

## Configuration

Rate limiting can be configured in `config.yaml`:

```yaml
rate_limit:
  # Enable/disable rate limiting globally
  enabled: true

  # Authentication endpoints (stricter limits)
  auth_max: 5           # Maximum requests
  auth_expiration: 1m   # Per time window

  # General API endpoints
  api_max: 100          # Maximum requests
  api_expiration: 1m    # Per time window

  # Health check endpoint (0 = no limit)
  health_check_max: 0

  # Continue on failed IP lookup
  skip_failed_lookup: true
```

### Environment Variables

You can override rate limit settings using environment variables:

```bash
export DATASYNC_RATE_LIMIT_ENABLED=true
export DATASYNC_RATE_LIMIT_AUTH_MAX=5
export DATASYNC_RATE_LIMIT_AUTH_EXPIRATION=1m
export DATASYNC_RATE_LIMIT_API_MAX=100
export DATASYNC_RATE_LIMIT_API_EXPIRATION=1m
```

## Response Format

When a rate limit is exceeded, the API returns:

**Status Code:** `429 Too Many Requests`

**Response Body:**
```json
{
  "success": false,
  "error": "Rate limit exceeded. Please try again later.",
  "details": {
    "limit": 5,
    "window": "1m0s"
  }
}
```

## Implementation Details

### Key Generation
Rate limits are applied per IP address using `c.IP()` as the key. This means:
- Each unique IP address has its own rate limit counter
- Rate limits reset after the expiration window (e.g., 1 minute)
- Requests from different IPs don't interfere with each other

### Storage
The default implementation uses in-memory storage for rate limit counters:
- Fast and efficient for single-instance deployments
- Counters are lost on server restart
- For multi-instance deployments, consider using a shared storage backend (Redis/Dragonfly)

### Logging
When a rate limit is exceeded, the middleware logs:
- IP address
- Request path and method
- Rate limit type (auth, api, health)
- Limit configuration (max requests, time window)

Example log:
```json
{
  "level": "warn",
  "ip": "192.168.1.100",
  "path": "/api/v1/auth/login",
  "method": "POST",
  "rate_limit_type": "auth",
  "max_requests": 5,
  "window": 60000000000,
  "message": "Rate limit exceeded"
}
```

## Security Considerations

### Brute Force Protection
The strict rate limit on authentication endpoints (5 req/min) helps prevent:
- Password guessing attacks
- Credential stuffing
- Token brute forcing

### DoS Protection
The moderate rate limit on API endpoints (100 req/min) helps prevent:
- Denial of Service attacks
- Resource exhaustion
- API abuse

### IP-Based Limitations
Rate limiting by IP address has limitations:
- Users behind NAT/proxy may share the same IP
- Attackers can use multiple IPs to bypass limits
- Consider implementing user-based rate limiting for authenticated endpoints

## Production Recommendations

1. **Adjust limits based on usage patterns:**
   - Monitor API usage metrics
   - Set limits that accommodate 99th percentile usage
   - Gradually tighten limits if abuse is detected

2. **Use distributed storage for multi-instance deployments:**
   ```yaml
   # Example using Redis/Dragonfly
   cache:
     type: "dragonfly"
     dragonfly_url: "redis-cluster:6379"
   ```

3. **Implement user-based rate limiting:**
   - Add per-user limits in addition to IP-based limits
   - Store user ID in rate limit key: `{userID}:{ip}`

4. **Set up monitoring:**
   - Alert on high rate limit rejection rates
   - Track which endpoints are being rate limited
   - Monitor for potential attacks

5. **Configure CORS properly:**
   - Restrict origins to prevent unauthorized cross-origin requests
   - See `cors.allowed_origins` in config.yaml

## Testing

To test rate limiting:

```bash
# Test auth endpoint rate limit (5 req/min)
for i in {1..10}; do
  curl -X POST http://localhost:8080/api/v1/auth/login \
    -H "Content-Type: application/json" \
    -d '{"email":"test@example.com","password":"test"}'
  echo ""
done

# Test API endpoint rate limit (100 req/min)
for i in {1..150}; do
  curl http://localhost:8080/api/v1/sources \
    -H "Authorization: Bearer YOUR_TOKEN"
  echo ""
done
```

Expected behavior:
- First 5 login requests succeed or fail based on credentials
- 6th+ login requests return 429 status
- First 100 API requests succeed
- 101st+ API requests return 429 status

## Middleware Architecture

The rate limiting middleware is organized as follows:

```
internal/api/middleware/
├── ratelimit.go          # Rate limiting implementation
├── auth.go               # Authentication middleware
└── logger.go             # Request logging middleware

pkg/config/
└── config.go             # Rate limit configuration
```

### Middleware Chain Order

1. Recovery (panic recovery)
2. Request ID (assigns unique ID)
3. Logger (logs all requests)
4. CORS (cross-origin handling)
5. Compression (response compression)
6. **Rate Limiter (applied per route group)**
7. Auth (JWT validation, if required)

## Future Enhancements

1. **Sliding window algorithm:** More accurate rate limiting
2. **User-based limits:** Per-user quotas for authenticated endpoints
3. **Dynamic limits:** Adjust based on server load
4. **Whitelist/Blacklist:** IP-based allow/deny lists
5. **Rate limit headers:** Add `X-RateLimit-*` headers to responses
6. **Custom error messages:** Configurable rate limit responses
