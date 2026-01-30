# Test Utilities Quick Start

Quick reference for writing tests with the 400Stream test infrastructure.

## Import Statement

```go
import (
    "testing"
    "github.com/datasync/internal/testutil"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)
```

## HTTP Handler Test

```go
func TestMyHandler(t *testing.T) {
    // Setup
    helper := testutil.NewHTTPTestHelper(t)
    helper.App.Get("/api/users", GetUsersHandler)

    // Execute
    resp := helper.Get("/api/users", nil)

    // Assert
    helper.AssertStatus(resp, 200)

    var result MyResponse
    helper.ParseJSON(resp, &result)
    assert.Equal(t, "expected", result.Value)
}
```

## HTTP Handler with Auth

```go
func TestProtectedHandler(t *testing.T) {
    helper := testutil.NewHTTPTestHelper(t)
    helper.App.Get("/api/protected", ProtectedHandler)

    token := "your-jwt-token"
    resp := helper.Get("/api/protected", testutil.WithAuthHeader(token))

    helper.AssertStatus(resp, 200)
}
```

## Service Test with Mocks

```go
func TestMyService_DoSomething(t *testing.T) {
    // Setup
    mockRepo := new(testutil.MockUserRepository)
    logger := testutil.NewTestLogger()
    cfg := testutil.NewTestConfig()

    service := &MyService{
        userRepo: mockRepo,
        logger:   logger,
        config:   cfg,
    }

    // Mock setup
    testUser := testutil.NewTestUser()
    mockRepo.On("GetByID", testUser.ID).Return(testUser, nil)

    // Execute
    result, err := service.DoSomething(testUser.ID)

    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, result)
    mockRepo.AssertExpectations(t)
}
```

## Repository Test

```go
func TestUserRepository_Create(t *testing.T) {
    // Setup
    db := testutil.SetupTestDB(t)
    defer db.Close()

    repo := repository.NewUserRepository(db, testutil.NewTestLogger())

    // Execute
    user := testutil.NewTestUser()
    err := repo.Create(user)

    // Assert
    assert.NoError(t, err)
    assert.NotEqual(t, uuid.Nil, user.ID)
}
```

## Table-Driven Test

```go
func TestValidation(t *testing.T) {
    tests := []struct {
        name        string
        input       string
        expected    string
        expectError bool
    }{
        {"valid", "test@example.com", "test@example.com", false},
        {"invalid", "not-email", "", true},
        {"empty", "", "", true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := Validate(tt.input)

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

## Available Fixtures

```go
user := testutil.NewTestUser()                  // Regular user
admin := testutil.NewTestAdminUser()            // Admin user
source := testutil.NewTestSourceConnection()    // AS/400 connection
target := testutil.NewTestTargetConnection()    // PostgreSQL connection
mapping := testutil.NewTestTableMapping()       // Table mapping
column := testutil.NewTestColumnMapping(mappingID) // Column mapping
```

## Available Mocks

```go
mockUserRepo := new(testutil.MockUserRepository)
mockSourceRepo := new(testutil.MockSourceRepository)
mockTargetRepo := new(testutil.MockTargetRepository)
mockMappingRepo := new(testutil.MockMappingRepository)
mockConnector := new(testutil.MockConnectorClient)
```

## Common Assertions

```go
// Status codes
helper.AssertStatus(resp, 200)

// Errors
assert.NoError(t, err)
assert.Error(t, err)
require.NoError(t, err)  // Fails test immediately

// Equality
assert.Equal(t, expected, actual)
assert.NotEqual(t, unexpected, actual)

// Nil checks
assert.Nil(t, value)
assert.NotNil(t, value)

// Booleans
assert.True(t, condition)
assert.False(t, condition)

// Collections
assert.Len(t, slice, 5)
assert.Empty(t, slice)
assert.NotEmpty(t, slice)
assert.Contains(t, slice, item)

// Time
assert.WithinDuration(t, expected, actual, 1*time.Second)
```

## Running Tests

```bash
# All tests
go test ./...

# Specific package
go test ./internal/services/...

# Specific test
go test -run TestMyFunction ./path/to/package

# With coverage
go test -cover ./...

# Verbose
go test -v ./...

# Race detection
go test -race ./...
```

## Test File Naming

- Test files: `*_test.go`
- Must be in same package as code being tested
- Or use `package <name>_test` for black-box testing

## Best Practices

1. Use `t.Helper()` in helper functions
2. Always call `mockRepo.AssertExpectations(t)`
3. Use `require` for setup that must succeed
4. Use `assert` for actual test assertions
5. Name tests: `Test<Type>_<Method>_<Scenario>`
6. Keep tests independent and idempotent
7. Use table-driven tests for multiple scenarios
8. Test happy path AND error cases
