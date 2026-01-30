# Test Utilities

This package provides test utilities, helpers, fixtures, and mocks for testing the 400Stream application.

## Overview

- **fixtures.go** - Pre-built test data (users, connections, mappings)
- **mocks.go** - Mock implementations of repositories and clients
- **helpers.go** - HTTP testing helpers and test configuration

## Usage Examples

### Basic HTTP Handler Test

```go
func TestMyHandler(t *testing.T) {
    // Setup
    helper := testutil.NewHTTPTestHelper(t)
    helper.App.Get("/api/endpoint", MyHandler)

    // Execute
    resp := helper.Get("/api/endpoint", nil)

    // Assert
    assert.Equal(t, 200, resp.Code)

    var result MyResponse
    helper.ParseJSON(resp, &result)
    assert.Equal(t, "expected", result.Value)
}
```

### Testing with Authentication

```go
func TestProtectedHandler(t *testing.T) {
    helper := testutil.NewHTTPTestHelper(t)

    // Generate a test token
    token := "your-jwt-token"

    // Make authenticated request
    resp := helper.Get("/api/protected", testutil.WithAuthHeader(token))

    assert.Equal(t, 200, resp.Code)
}
```

### Service Tests with Mocks

```go
func TestMyService(t *testing.T) {
    // Create mocks
    mockRepo := new(testutil.MockUserRepository)
    logger := testutil.NewTestLogger()
    cfg := testutil.NewTestConfig()

    // Setup expectations
    testUser := testutil.NewTestUser()
    mockRepo.On("GetByID", testUser.ID).Return(testUser, nil)

    // Create service with mocks
    service := &MyService{
        userRepo: mockRepo,
        logger:   logger,
        config:   cfg,
    }

    // Execute
    result, err := service.DoSomething(testUser.ID)

    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, result)
    mockRepo.AssertExpectations(t)
}
```

### Using Test Fixtures

```go
func TestWithFixtures(t *testing.T) {
    // Create test data
    user := testutil.NewTestUser()
    source := testutil.NewTestSourceConnection()
    target := testutil.NewTestTargetConnection()
    mapping := testutil.NewTestTableMapping()

    // Use in your tests
    assert.Equal(t, "test@example.com", user.Email)
    assert.Equal(t, "Test AS/400", source.Name)
}
```

## Available Mocks

### MockUserRepository
Mock for user data access operations.

Methods:
- `GetByID(id uuid.UUID) (*models.User, error)`
- `GetByEmail(email string) (*models.User, error)`
- `Create(user *models.User) error`
- `Update(user *models.User) error`
- `UpdatePassword(userID uuid.UUID, passwordHash string) error`
- `List(limit, offset int) ([]*models.User, error)`
- `Count() (int, error)`

### MockSourceRepository
Mock for AS/400 source connection operations.

### MockTargetRepository
Mock for target database connection operations.

### MockMappingRepository
Mock for table mapping operations.

### MockConnectorClient
Mock for JT400 connector client operations.

Methods:
- `TestConnectionByID(ctx, id) error`
- `ListTables(ctx, id) ([]TableInfo, error)`
- `GetTableColumns(ctx, id, table) ([]ColumnInfo, error)`
- `GetTableRowCount(ctx, id, table) (*TableRowCount, error)`
- `ReadJournalEntries(ctx, id, request) ([]JournalEntry, error)`

## Test Fixtures

### NewTestUser()
Creates a user with:
- Email: test@example.com
- Password: password123 (hashed)
- Role: user
- Active: true

### NewTestAdminUser()
Creates an admin user with:
- Email: admin@example.com
- Password: admin123 (hashed)
- Role: admin
- Active: true

### NewTestSourceConnection()
Creates a test AS/400 source connection.

### NewTestTargetConnection()
Creates a test PostgreSQL target connection.

### NewTestTableMapping()
Creates a test table mapping.

### NewTestColumnMapping(tableMappingID)
Creates a test column mapping for a given table mapping.

## Helper Functions

### NewTestLogger()
Returns a zerolog.Logger with output disabled (for quiet tests).

### NewTestConfig()
Returns a *config.Config with test-appropriate defaults:
- In-memory SQLite database
- Test JWT secret
- Test encryption key

### NewTestFiberApp()
Returns a configured *fiber.App for testing handlers.

## HTTPTestHelper

Convenient wrapper for testing HTTP handlers.

### Methods

- `Get(path, headers)` - Perform GET request
- `Post(path, body, headers)` - Perform POST request
- `Put(path, body, headers)` - Perform PUT request
- `Patch(path, body, headers)` - Perform PATCH request
- `Delete(path, headers)` - Perform DELETE request
- `ParseJSON(resp, v)` - Parse response body as JSON
- `AssertStatus(resp, expectedStatus)` - Assert HTTP status code
- `AssertJSONResponse(resp, status, v)` - Assert status and parse JSON

## Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests verbosely
go test -v ./...

# Run specific test
go test -run TestHealthCheck ./internal/api/handlers

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

## Best Practices

1. **Use mocks for external dependencies** - Mock repositories, HTTP clients, etc.
2. **Use fixtures for test data** - Prefer `NewTestUser()` over manual struct creation
3. **Use HTTPTestHelper** - Simplifies handler testing with consistent patterns
4. **Assert expectations** - Always call `mock.AssertExpectations(t)` after tests
5. **Clean setup** - Keep test setup code minimal and reusable
6. **Test behavior, not implementation** - Focus on inputs/outputs, not internals
7. **Use table-driven tests** - For testing multiple scenarios of the same behavior

## Example: Table-Driven Test

```go
func TestMyFunction(t *testing.T) {
    tests := []struct {
        name        string
        input       string
        expected    string
        expectError bool
    }{
        {"valid input", "test", "TEST", false},
        {"empty input", "", "", true},
        {"special chars", "test!", "TEST!", false},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := MyFunction(tt.input)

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
