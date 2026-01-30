# Testing Guide

This document describes the testing infrastructure and best practices for the 400Stream project.

## Overview

400Stream uses a multi-layered testing approach:

1. **Unit Tests** - Test individual functions and methods in isolation
2. **Integration Tests** - Test interactions between components (repositories, services, handlers)
3. **E2E Tests** - Test complete user workflows (planned)

## Test Infrastructure

### Test Utilities (`internal/testutil/`)

The `testutil` package provides:

- **Fixtures** - Pre-built test data (users, connections, mappings)
- **Mocks** - Mock implementations of repositories and external clients
- **Helpers** - HTTP testing utilities and test configuration

See [internal/testutil/README.md](internal/testutil/README.md) for detailed documentation.

## Running Tests

```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run specific package tests
go test ./internal/services/...

# Run specific test
go test -run TestHealthCheck ./internal/api/handlers

# Verbose output
go test -v ./...

# With race detection
go test -race ./...
```

## Test Structure

### Handler Tests

Handler tests verify HTTP endpoints work correctly.

**Location:** `internal/api/handlers/*_test.go`

**Example:**
```go
func TestHealthCheck_Success(t *testing.T) {
    // Setup
    helper := testutil.NewHTTPTestHelper(t)
    helper.App.Get("/health", HealthCheck)

    // Execute
    resp := helper.Get("/health", nil)

    // Assert
    assert.Equal(t, 200, resp.Code)

    var result HealthResponse
    helper.ParseJSON(resp, &result)
    assert.Equal(t, "healthy", result.Status)
}
```

### Service Tests

Service tests verify business logic using mocked repositories.

**Location:** `internal/services/*_test.go`

**Example:**
```go
func TestAuthService_Login_Success(t *testing.T) {
    // Setup mocks
    mockUserRepo := new(testutil.MockUserRepository)
    logger := testutil.NewTestLogger()
    cfg := testutil.NewTestConfig()

    service := &AuthService{
        config:   cfg,
        userRepo: mockUserRepo,
        logger:   logger,
    }

    // Setup expectations
    testUser := testutil.NewTestUser()
    mockUserRepo.On("GetByEmail", "user@example.com").Return(testUser, nil)

    // Execute
    accessToken, refreshToken, user, err := service.Login("user@example.com", "password123")

    // Assert
    assert.NoError(t, err)
    assert.NotEmpty(t, accessToken)
    assert.NotEmpty(t, refreshToken)
    assert.Equal(t, testUser.ID, user.ID)

    mockUserRepo.AssertExpectations(t)
}
```

### Repository Tests

Repository tests verify database operations. These should use a test database (in-memory SQLite or test PostgreSQL instance).

**Location:** `internal/repository/*_test.go` (to be implemented)

**Pattern:**
```go
func TestUserRepository_Create(t *testing.T) {
    // Setup test database
    db := setupTestDB(t)
    defer db.Close()

    repo := repository.NewUserRepository(db, testutil.NewTestLogger())

    // Execute
    user := testutil.NewTestUser()
    err := repo.Create(user)

    // Assert
    assert.NoError(t, err)
    assert.NotEqual(t, uuid.Nil, user.ID)
    assert.False(t, user.CreatedAt.IsZero())
}
```

## Writing Good Tests

### 1. Follow the Arrange-Act-Assert Pattern

```go
func TestSomething(t *testing.T) {
    // Arrange - Setup test data and dependencies
    helper := testutil.NewHTTPTestHelper(t)
    helper.App.Get("/endpoint", MyHandler)

    // Act - Execute the code being tested
    resp := helper.Get("/endpoint", nil)

    // Assert - Verify the results
    assert.Equal(t, 200, resp.Code)
}
```

### 2. Use Table-Driven Tests for Multiple Scenarios

```go
func TestValidation(t *testing.T) {
    tests := []struct {
        name        string
        input       string
        expected    string
        expectError bool
    }{
        {"valid email", "user@example.com", "user@example.com", false},
        {"invalid email", "not-an-email", "", true},
        {"empty email", "", "", true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := ValidateEmail(tt.input)

            if tt.expectError {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
                assert.Equal(t, tt.expected, result)
            }
        })
    }
}
```

### 3. Use Descriptive Test Names

Test names should describe:
- What is being tested
- The scenario/condition
- The expected outcome

**Good:**
- `TestAuthService_Login_Success`
- `TestAuthService_Login_InvalidPassword`
- `TestUserRepository_Create_DuplicateEmail`

**Bad:**
- `TestLogin`
- `TestCreate`
- `TestFunc1`

### 4. Test Both Happy Path and Error Cases

```go
func TestSomething(t *testing.T) {
    // Test success case
    t.Run("Success", func(t *testing.T) {
        // ...
    })

    // Test error cases
    t.Run("InvalidInput", func(t *testing.T) {
        // ...
    })

    t.Run("DatabaseError", func(t *testing.T) {
        // ...
    })
}
```

### 5. Keep Tests Independent

Each test should:
- Set up its own test data
- Not depend on other tests
- Clean up after itself

### 6. Use Mocks for External Dependencies

Always mock:
- Database repositories
- External HTTP clients (JT400 connector)
- Time-dependent operations
- File system operations

```go
// Good - uses mock
mockRepo := new(testutil.MockUserRepository)
mockRepo.On("GetByID", userID).Return(testUser, nil)

// Bad - uses real database
db, _ := sql.Open("postgres", realDBURL)
```

### 7. Assert Mock Expectations

Always verify mock calls were made as expected:

```go
mockRepo := new(testutil.MockUserRepository)
mockRepo.On("Create", mock.Anything).Return(nil)

// ... execute code that should call Create ...

mockRepo.AssertExpectations(t)  // Important!
```

## Test Coverage Goals

Aim for:
- **80%+ overall coverage** for business logic
- **90%+ coverage** for critical paths (authentication, CDC pipeline, data transformation)
- **100% coverage** for utility functions

Check coverage:
```bash
make test-coverage
open coverage.html
```

## Testing Priorities

Based on the CLAUDE.md, tests should be implemented in this order:

### Phase 1: Foundation (Current)
- [x] Test infrastructure setup
- [x] Handler test examples (health, errors)
- [x] Service test examples (auth)
- [ ] Repository tests with test database

### Phase 2: Core Services
- [ ] Source connection service tests
- [ ] Target connection service tests
- [ ] Table mapping service tests
- [ ] CDC orchestration service tests
- [ ] Initial load service tests

### Phase 3: API Integration
- [ ] Auth handler tests (login, refresh, me)
- [ ] Source handler tests (CRUD, test connection, list tables)
- [ ] Target handler tests (CRUD, test connection)
- [ ] Mapping handler tests (CRUD, column mappings)
- [ ] CDC job handler tests

### Phase 4: CDC Pipeline
- [ ] Extractor tests (journal reading)
- [ ] Transformer tests (type conversion)
- [ ] Loader tests (target writes)
- [ ] End-to-end CDC tests

### Phase 5: Advanced
- [ ] Middleware tests (auth, CORS, logging)
- [ ] Validation tests
- [ ] Error handling tests
- [ ] Performance tests
- [ ] Load tests

## Common Patterns

### Testing HTTP Handlers

```go
func TestMyHandler(t *testing.T) {
    helper := testutil.NewHTTPTestHelper(t)

    // Register handler
    helper.App.Post("/api/endpoint", MyHandler)

    // Make request
    body := map[string]string{"key": "value"}
    resp := helper.Post("/api/endpoint", body, nil)

    // Verify response
    helper.AssertStatus(resp, 200)

    var result MyResponse
    helper.ParseJSON(resp, &result)
    assert.Equal(t, "expected", result.Field)
}
```

### Testing with Authentication

```go
func TestProtectedEndpoint(t *testing.T) {
    helper := testutil.NewHTTPTestHelper(t)
    helper.App.Get("/api/protected", MyProtectedHandler)

    // Generate test token
    cfg := testutil.NewTestConfig()
    authService := services.NewAuthService(cfg, mockRepo, logger)
    testUser := testutil.NewTestUser()
    token, _ := authService.GenerateAccessToken(testUser)

    // Make authenticated request
    resp := helper.Get("/api/protected", testutil.WithAuthHeader(token))

    helper.AssertStatus(resp, 200)
}
```

### Testing Services with Multiple Dependencies

```go
func TestComplexService(t *testing.T) {
    // Setup all mocks
    mockUserRepo := new(testutil.MockUserRepository)
    mockSourceRepo := new(testutil.MockSourceRepository)
    mockConnectorClient := new(testutil.MockConnectorClient)

    logger := testutil.NewTestLogger()
    cfg := testutil.NewTestConfig()

    // Create service
    service := &MyService{
        userRepo:   mockUserRepo,
        sourceRepo: mockSourceRepo,
        connector:  mockConnectorClient,
        logger:     logger,
        config:     cfg,
    }

    // Setup expectations for all mocks
    testUser := testutil.NewTestUser()
    testSource := testutil.NewTestSourceConnection()

    mockUserRepo.On("GetByID", testUser.ID).Return(testUser, nil)
    mockSourceRepo.On("GetByID", testSource.ID).Return(testSource, nil)
    mockConnectorClient.On("TestConnectionByID", mock.Anything, testSource.ID).Return(nil)

    // Execute
    result, err := service.DoSomething(testUser.ID, testSource.ID)

    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, result)

    // Verify all mocks
    mockUserRepo.AssertExpectations(t)
    mockSourceRepo.AssertExpectations(t)
    mockConnectorClient.AssertExpectations(t)
}
```

## CI/CD Integration

Tests run automatically via GitHub Actions. The workflow is defined in `.github/workflows/test.yml`:

```yaml
# .github/workflows/test.yml
name: Tests
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.21'
      - name: Run tests
        run: make test
      - name: Upload coverage
        uses: codecov/codecov-action@v4
        with:
          file: ./coverage.out
```

The workflow:
- Runs on every push and pull request
- Sets up Go 1.21
- Runs all tests with `make test`
- Uploads coverage to Codecov

## Troubleshooting

### Tests are slow
- Use in-memory databases (SQLite `:memory:`)
- Mock external services
- Run tests in parallel: `go test -parallel 4 ./...`

### Flaky tests
- Check for race conditions: `go test -race ./...`
- Avoid time-dependent assertions (use `WithinDuration`)
- Ensure tests are independent

### Mock expectations not met
- Call `mock.AssertExpectations(t)` at the end of tests
- Verify mock setup matches actual calls
- Use `mock.Anything` for flexible matching

## Resources

- [Go Testing Package](https://pkg.go.dev/testing)
- [Testify Documentation](https://github.com/stretchr/testify)
- [Fiber Testing](https://docs.gofiber.io/guide/testing)
- [Table-Driven Tests](https://dave.cheney.net/2019/05/07/prefer-table-driven-tests)
