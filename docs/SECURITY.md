# Security Documentation

## Overview

This document outlines the security practices, configurations, and guidelines for the 400Stream platform.

## Security Architecture

### Authentication & Authorization

**JWT-based Authentication:**
- Access tokens expire in 15 minutes (default)
- Refresh tokens expire in 7 days (default)
- Tokens include JTI (JWT ID) for blacklist tracking
- Tokens are invalidated on logout using a blacklist mechanism
- All tokens use HMAC-SHA256 signing

**Role-Based Access Control (RBAC):**
- Three roles: Admin, User, Viewer
- Role enforcement at the middleware level
- All authenticated endpoints require valid JWT tokens

**Password Security:**
- Passwords hashed using bcrypt (cost factor: 10)
- Minimum password length enforced at application level
- Passwords never logged or returned in API responses
- Database passwords encrypted at rest using AES-256-GCM

### Encryption

**Credential Encryption:**
- Algorithm: AES-256-GCM (Galois/Counter Mode)
- Key size: 256 bits (32 bytes)
- Authenticated encryption with integrity checks
- Unique nonce generated per encryption operation
- Used for: AS/400 passwords, target database passwords

**Encryption Key Management:**
- Encryption key stored in configuration file
- MUST be changed in production
- Key should be 32 bytes (256 bits) exactly
- Recommended: Use environment variables or secret management system

### Input Validation

**Validation Rules:**
- Database names: alphanumeric, underscore, hyphen (max 64 chars)
- Table names: alphanumeric, underscore (max 128 chars)
- Column names: alphanumeric, underscore (max 64 chars)
- AS/400 library names: must start with letter, max 10 chars
- Host names: valid hostname or IP address format
- Port numbers: 1-65535

**SQL Injection Prevention:**
- All database queries use parameterized statements
- No string concatenation in SQL queries
- Table/column names validated before use
- UUIDs used for primary keys (not susceptible to manipulation)

### Network Security

**CORS (Cross-Origin Resource Sharing):**
- Configurable allowed origins
- Development: localhost:3000, localhost:5173
- Production: MUST be restricted to specific domains
- Credentials support: configurable (default: false)

**Rate Limiting:**
- Authentication endpoints: 5 requests/minute (prevents brute force)
- API endpoints: 100 requests/minute
- Health check: no limit
- Rate limiting by IP address
- Failed requests are counted

**TLS/SSL:**
- TLS recommended for all production deployments
- Configure at reverse proxy level (nginx, traefik)
- Minimum TLS version: 1.2
- Strong cipher suites recommended

### Security Headers

**Implemented:**
- Request ID tracking for audit trails
- Recovery middleware with stack traces (disable in production)
- Compression for response optimization

**Recommended (via reverse proxy):**
- Strict-Transport-Security: max-age=31536000; includeSubDomains
- X-Content-Type-Options: nosniff
- X-Frame-Options: DENY
- X-XSS-Protection: 1; mode=block
- Content-Security-Policy: appropriate policy for your deployment

## OWASP Top 10 Assessment (2021)

### A01:2021 - Broken Access Control
**Status:** MITIGATED
- JWT authentication on all protected endpoints
- Role-based access control implemented
- User context stored in request locals
- No role checks currently implemented on routes (see Recommendations)

**Recommendations:**
- Add role-based restrictions to sensitive operations (DELETE, system config)
- Implement resource ownership checks (users can only modify their own data)

### A02:2021 - Cryptographic Failures
**Status:** SECURE
- AES-256-GCM for credential encryption
- bcrypt (cost 10) for password hashing
- JWT tokens with HMAC-SHA256
- Secure random number generation

**Recommendations:**
- Use key management system (AWS KMS, HashiCorp Vault) in production
- Rotate encryption keys periodically
- Increase bcrypt cost to 12 for production

### A03:2021 - Injection
**Status:** SECURE
- Parameterized SQL queries throughout
- Input validation on all user inputs
- Table/column names validated with whitelist approach
- No command injection vectors identified

**Recommendations:**
- Continue code review for any dynamic SQL construction
- Add validation tests for edge cases

### A04:2021 - Insecure Design
**Status:** SECURE
- Separation of concerns (repository, service, handler layers)
- Token blacklist for logout invalidation
- Health monitoring for CDC jobs
- Audit logging for all CRUD operations

**Recommendations:**
- Implement account lockout after failed login attempts
- Add IP-based restrictions for admin operations
- Implement security event monitoring

### A05:2021 - Security Misconfiguration
**Status:** NEEDS ATTENTION
- Default secrets in example configuration
- Stack traces enabled in error handler
- Wildcard CORS allowed if not configured

**Recommendations:**
- Force secret rotation on first deployment
- Disable stack traces in production
- Reject wildcard CORS in production mode
- Add security headers via middleware

### A06:2021 - Vulnerable and Outdated Components
**Status:** NEEDS REVIEW
- Dependencies: Go 1.19, Fiber v2, JWT v5
- No automated vulnerability scanning detected

**Recommendations:**
- Run govulncheck regularly: `go install golang.org/x/vuln/cmd/govulncheck@latest`
- Update Go to latest stable version (1.21+)
- Implement dependency scanning in CI/CD pipeline
- Review and update dependencies quarterly

### A07:2021 - Identification and Authentication Failures
**Status:** SECURE
- Strong password hashing (bcrypt)
- Token expiration and refresh mechanism
- Token blacklist on logout
- Rate limiting on authentication endpoints

**Recommendations:**
- Implement MFA (Multi-Factor Authentication)
- Add password complexity requirements
- Implement account lockout after failed attempts
- Add CAPTCHA after multiple failed logins

### A08:2021 - Software and Data Integrity Failures
**Status:** NEEDS ATTENTION
- No code signing detected
- No integrity checks on downloaded components

**Recommendations:**
- Implement checksum verification for Docker images
- Sign releases with GPG
- Use trusted registries for dependencies
- Implement SBOM (Software Bill of Materials)

### A09:2021 - Security Logging and Monitoring Failures
**Status:** PARTIAL
- Audit logging for CRUD operations
- Structured logging with zerolog
- Request ID tracking
- Rate limit violations logged

**Recommendations:**
- Add security event monitoring (failed logins, privilege escalation attempts)
- Implement log aggregation (ELK, Splunk, Grafana Loki)
- Alert on security-relevant events
- Log retention policy (90+ days)

### A10:2021 - Server-Side Request Forgery (SSRF)
**Status:** SECURE
- No external URL handling from user input
- Connection testing uses validated inputs
- JT400 connector uses validated host/port combinations

**Recommendations:**
- Add allowlist for external API calls if feature added
- Validate and sanitize all URLs if external integrations added

## Configuration Hardening

### Production Deployment Checklist

#### Required Changes:

1. **Authentication Secrets:**
   ```yaml
   auth:
     secret_key: "<generate-secure-64-char-random-string>"
   ```
   Generate with: `openssl rand -base64 48`

2. **Encryption Key:**
   ```yaml
   encryption:
     key: "<exactly-32-bytes>"
   ```
   Generate with: `openssl rand -base64 32 | cut -c1-32`

3. **CORS Configuration:**
   ```yaml
   cors:
     allowed_origins:
       - "https://yourdomain.com"
       - "https://app.yourdomain.com"
     allow_credentials: true
   ```

4. **Logging:**
   ```yaml
   log:
     level: "warn"  # or "info", not "debug"
     format: "json"
     output: "file"
     file_path: "/var/log/datasync/datasync.log"
   ```

5. **Database:**
   ```yaml
   database:
     dsn: "postgres://user:pass@host:5432/db?sslmode=require"
   ```

#### Recommended Changes:

1. **Use Environment Variables:**
   - `DATASYNC_AUTH_SECRET_KEY`
   - `DATASYNC_ENCRYPTION_KEY`
   - `DATASYNC_DATABASE_DSN`

2. **Disable Debug Features:**
   - Set `EnableStackTrace: false` in production
   - Remove or protect Swagger documentation endpoint

3. **Rate Limiting:**
   ```yaml
   rate_limit:
     enabled: true
     auth_max: 3  # Stricter for production
     auth_expiration: 5m  # Longer window
   ```

4. **Database Connection:**
   - Use SSL/TLS for database connections
   - Restrict database user permissions
   - Use connection pooling settings appropriate for load

## Incident Response

### Security Event Classification

**Critical Events:**
- Multiple failed authentication attempts from single IP
- Unauthorized access attempts to admin endpoints
- Database connection failures
- Encryption/decryption errors

**Warning Events:**
- Rate limit violations
- Invalid token usage
- Access to non-existent resources (potential scanning)

**Info Events:**
- Successful authentication
- Resource creation/modification
- Configuration changes

### Response Procedures

1. **Suspected Breach:**
   - Immediately rotate all secrets (JWT, encryption keys)
   - Review audit logs for unauthorized access
   - Check database for data exfiltration
   - Notify affected users if PII compromised

2. **Brute Force Attack:**
   - Block offending IP addresses at firewall level
   - Review rate limiting configuration
   - Consider implementing CAPTCHA
   - Review authentication logs

3. **Data Integrity Issues:**
   - Stop affected CDC/replication jobs
   - Verify database backups
   - Review encryption key integrity
   - Validate recent data modifications

## Security Testing

### Recommended Tests

1. **Authentication Testing:**
   - Test JWT expiration and refresh
   - Verify token invalidation on logout
   - Test password reset flow (if implemented)
   - Verify rate limiting effectiveness

2. **Authorization Testing:**
   - Test role-based access control
   - Verify users cannot access other users' resources
   - Test privilege escalation attempts

3. **Input Validation Testing:**
   - SQL injection attempts on all inputs
   - XSS attempts in text fields
   - Path traversal in file operations
   - Command injection in connection parameters

4. **Cryptography Testing:**
   - Verify encrypted data cannot be decrypted without key
   - Test encryption key rotation
   - Verify password hashes cannot be reversed

### Penetration Testing

Recommended annual penetration testing covering:
- Authentication and session management
- Authorization and access control
- Input validation and injection attacks
- Cryptography implementation
- API security
- Infrastructure security

## Vulnerability Disclosure

### Reporting Security Issues

If you discover a security vulnerability:

1. **Do NOT** open a public GitHub issue
2. Email security contact: security@datasync.example.com
3. Include:
   - Description of the vulnerability
   - Steps to reproduce
   - Potential impact
   - Suggested fix (if available)

### Response Timeline

- Acknowledgment: Within 48 hours
- Initial assessment: Within 1 week
- Fix development: Based on severity
- Public disclosure: After fix is deployed (90 days maximum)

## Security Updates

### Update Policy

- Security patches: Released immediately
- Dependency updates: Monthly review
- Go version updates: Quarterly review
- Major version updates: As needed with full testing

### Notification Channels

- Security advisories: GitHub Security Advisories
- Release notes: Include security fixes prominently
- Mailing list: security-announce@datasync.example.com

## Compliance Considerations

### Data Protection

**GDPR Compliance:**
- User consent for data processing
- Right to data deletion
- Data portability
- Breach notification procedures

**Data Retention:**
- Audit logs: 90 days minimum
- User data: As per business requirements
- Deleted data: Secure erasure procedures

### Audit Requirements

**Logging Requirements:**
- User authentication (success and failure)
- Data access and modifications
- Configuration changes
- Security events

**Audit Log Protection:**
- Write-only access for application
- Separate storage from application data
- Encryption at rest
- Regular backup and verification

## Security Resources

### Tools

- **govulncheck:** Go vulnerability scanner
- **gosec:** Go security checker
- **golangci-lint:** Include security linters
- **OWASP ZAP:** API security testing
- **Burp Suite:** Web application security testing

### Training

Recommended security training for developers:
- OWASP Top 10
- Secure coding practices in Go
- JWT security best practices
- Cryptography fundamentals
- Threat modeling

### References

- [OWASP Top 10](https://owasp.org/www-project-top-ten/)
- [Go Security Policy](https://go.dev/security/)
- [JWT Best Practices](https://tools.ietf.org/html/rfc8725)
- [NIST Cryptographic Standards](https://csrc.nist.gov/publications)

## Last Updated

- Document Version: 1.0
- Last Review: 2026-01-25
- Next Review: 2026-04-25 (quarterly)

---

**Note:** This is a living document. Update it as security practices evolve and new threats emerge.
