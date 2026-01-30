# Input Validation Package

This package provides comprehensive input validation for the 400Stream API to prevent SQL injection, invalid data, and security vulnerabilities.

## Features

- **SQL Injection Prevention**: Strict validation of table names, column names, and database identifiers
- **Type-Safe Validation**: Validates ports, hosts, UUIDs, and other data types
- **Clear Error Messages**: Returns structured validation errors with field-level details
- **Comprehensive Coverage**: Validates all user inputs including AS/400 library names, job names, etc.

## Usage

### Basic Example

```go
package handlers

import (
    "github.com/datasync/pkg/validation"
    "github.com/gofiber/fiber/v2"
)

type CreateSourceRequest struct {
    Name     string `json:"name"`
    Host     string `json:"host"`
    Port     int    `json:"port"`
    Library  string `json:"library"`
    Username string `json:"username"`
    Password string `json:"password"`
}

func (r *CreateSourceRequest) Validate() error {
    v := validation.New()

    v.ConnectionName("name", r.Name)
    v.Host("host", r.Host)
    v.Port("port", r.Port)
    v.LibraryName("library", r.Library)
    v.Username("username", r.Username)
    v.Password("password", r.Password)

    if v.HasErrors() {
        return v.Errors()
    }
    return nil
}

func (h *Handler) Create(c *fiber.Ctx) error {
    var req CreateSourceRequest
    if err := c.BodyParser(&req); err != nil {
        return BadRequest(c, "Invalid request body")
    }

    // Validate request
    if err := req.Validate(); err != nil {
        return ValidationError(c, err.Error())
    }

    // Process request...
}
```

## Validation Methods

### String Validation

- **`Required(field, value string)`** - Validates that a field is not empty
- **`MinLength(field, value string, min int)`** - Validates minimum string length
- **`MaxLength(field, value string, max int)`** - Validates maximum string length

### Numeric Validation

- **`IntRange(field string, value, min, max int)`** - Validates integer is within range
- **`Port(field string, port int)`** - Validates port number (1-65535)

### Network Validation

- **`Host(field, host string)`** - Validates hostname or IP address
  - Accepts IPv4 addresses
  - Accepts valid hostnames (RFC compliant)

### Database Identifiers (SQL Injection Protection)

- **`DatabaseName(field, name string)`** - Validates database name
  - Max 64 characters
  - Alphanumeric, underscore, hyphen only

- **`TableName(field, name string)`** - Validates table name
  - Max 128 characters
  - Alphanumeric and underscore only (no hyphens)

- **`ColumnName(field, name string)`** - Validates column name
  - Max 64 characters
  - Alphanumeric and underscore only

### AS/400 Specific Validation

- **`LibraryName(field, name string)`** - Validates AS/400 library name
  - Max 10 characters
  - Must start with letter
  - Alphanumeric, dollar sign ($), underscore (_), at symbol (@)

### Application Validation

- **`JobName(field, name string)`** - Validates job name
  - Max 100 characters
  - Alphanumeric, space, hyphen, underscore

- **`ConnectionName(field, name string)`** - Validates connection name (same as job name)
- **`MappingName(field, name string)`** - Validates mapping name (same as job name)

### CDC Validation

- **`SnapshotMode(field, mode string)`** - Validates CDC snapshot mode
  - Allowed values: `initial`, `initial_only`, `never`, `when_needed`, `schema_only`

### Data Type Validation

- **`DataType(field, dataType string)`** - Validates data type string
  - Max 50 characters
  - Allows alphanumeric, underscore, parentheses (for types like VARCHAR(255))

### Authentication Validation

- **`Username(field, username string)`** - Validates username
  - Required
  - Max 64 characters

- **`Password(field, password string)`** - Validates password
  - Required
  - Max 256 characters

### Choice Validation

- **`OneOf(field, value string, allowed []string)`** - Validates value is in allowed list
  - Example: Database types (postgresql, mysql, sqlserver)

## Validation Rules

### Table and Column Names

**Why strict validation?**

Table and column names are directly used in SQL queries. Without proper validation, attackers could inject malicious SQL code:

```sql
-- Without validation, this could be injected:
tableName := "users; DROP TABLE users; --"

-- Results in:
SELECT * FROM users; DROP TABLE users; --
```

**Our protection:**

- Only alphanumeric characters and underscores allowed
- No spaces, special characters, or SQL keywords
- Length limits prevent buffer overflow attacks

### Host Validation

Validates both IP addresses and hostnames:

```go
v.Host("host", "192.168.1.1")     // Valid IP
v.Host("host", "example.com")      // Valid hostname
v.Host("host", "server.local")     // Valid hostname
v.Host("host", "invalid..host")    // Invalid (consecutive dots)
v.Host("host", "host with space")  // Invalid (contains space)
```

### Port Validation

```go
v.Port("port", 8080)   // Valid
v.Port("port", 443)    // Valid
v.Port("port", 0)      // Invalid (too low)
v.Port("port", 65536)  // Invalid (too high)
```

### Library Name (AS/400)

AS/400 library names have specific requirements:

```go
v.LibraryName("library", "MYLIB")    // Valid
v.LibraryName("library", "MY_LIB")   // Valid
v.LibraryName("library", "MY$LIB")   // Valid
v.LibraryName("library", "1MYLIB")   // Invalid (starts with number)
v.LibraryName("library", "TOOLONG1") // Invalid (>10 chars)
```

## Error Handling

### Single Error

```go
v := validation.New()
v.Required("name", "")

if v.HasErrors() {
    fmt.Println(v.Errors().Error())
    // Output: name: is required
}
```

### Multiple Errors

```go
v := validation.New()
v.Required("name", "")
v.Port("port", 99999)
v.TableName("table", "invalid table")

if v.HasErrors() {
    fmt.Println(v.Errors().Error())
    // Output: name: is required; port: must be between 1 and 65535; table: must contain only alphanumeric characters and underscores
}
```

### Structured Errors

```go
if v.HasErrors() {
    for _, err := range v.Errors() {
        fmt.Printf("Field: %s, Message: %s\n", err.Field, err.Message)
    }
}
```

### API Response

```go
if err := req.Validate(); err != nil {
    return c.Status(400).JSON(fiber.Map{
        "success": false,
        "error":   err.Error(),
        "code":    "VALIDATION_ERROR",
    })
}
```

## Integration with Handlers

### Source Connection Handler

```go
type CreateSourceRequest struct {
    Name     string `json:"name"`
    Host     string `json:"host"`
    Port     int    `json:"port"`
    Library  string `json:"library"`
    Username string `json:"username"`
    Password string `json:"password"`
}

func (r *CreateSourceRequest) Validate() error {
    v := validation.New()
    v.ConnectionName("name", r.Name)
    v.Host("host", r.Host)
    v.Port("port", r.Port)
    v.LibraryName("library", r.Library)
    v.Username("username", r.Username)
    v.Password("password", r.Password)

    if v.HasErrors() {
        return v.Errors()
    }
    return nil
}
```

### Target Connection Handler

```go
type CreateTargetRequest struct {
    Name         string `json:"name"`
    DBType       string `json:"db_type"`
    Host         string `json:"host"`
    Port         int    `json:"port"`
    DatabaseName string `json:"database_name"`
    SchemaName   string `json:"schema_name"`
    Username     string `json:"username"`
    Password     string `json:"password"`
}

func (r *CreateTargetRequest) Validate() error {
    v := validation.New()
    v.ConnectionName("name", r.Name)
    v.OneOf("db_type", r.DBType, []string{"postgresql", "mysql", "sqlserver"})
    v.Host("host", r.Host)
    v.Port("port", r.Port)
    v.DatabaseName("database_name", r.DatabaseName)
    if r.SchemaName != "" {
        v.DatabaseName("schema_name", r.SchemaName)
    }
    v.Username("username", r.Username)
    v.Password("password", r.Password)

    if v.HasErrors() {
        return v.Errors()
    }
    return nil
}
```

### Table Mapping Handler

```go
type CreateMappingRequest struct {
    Name               string                 `json:"name"`
    SourceConnectionID string                 `json:"source_connection_id"`
    TargetConnectionID string                 `json:"target_connection_id"`
    SourceTable        string                 `json:"source_table"`
    TargetTable        string                 `json:"target_table"`
    Columns            []ColumnMappingRequest `json:"columns"`
}

func (r *CreateMappingRequest) Validate() error {
    v := validation.New()
    v.MappingName("name", r.Name)
    v.Required("source_connection_id", r.SourceConnectionID)
    v.Required("target_connection_id", r.TargetConnectionID)
    v.TableName("source_table", r.SourceTable)
    v.TableName("target_table", r.TargetTable)

    if len(r.Columns) == 0 {
        v.AddError("columns", "at least one column mapping is required")
    }

    if v.HasErrors() {
        return v.Errors()
    }
    return nil
}
```

## Security Considerations

### SQL Injection Prevention

The validation package prevents SQL injection attacks by:

1. **Whitelist Approach**: Only allowing specific characters (alphanumeric, underscore)
2. **Length Limits**: Preventing buffer overflow attacks
3. **No Special Characters**: Blocking quotes, semicolons, and other SQL metacharacters
4. **No Spaces**: Preventing multi-word injection attempts

### Defense in Depth

Validation is the **first line of defense**. Additional protections:

1. Use parameterized queries (prepared statements)
2. Apply principle of least privilege for database users
3. Use ORM/query builders that escape values
4. Never concatenate user input directly into SQL

### Example Attack Prevention

```go
// Attack attempt:
tableName := "users; DROP TABLE users; --"

// Validation catches it:
v := validation.New()
v.TableName("table", tableName)
// Error: table: must contain only alphanumeric characters and underscores
```

## Testing

Run validation tests:

```bash
go test ./pkg/validation/...
```

Run with coverage:

```bash
go test -cover ./pkg/validation/...
```

## Summary

The validation package provides:

- SQL injection protection for all database identifiers
- Type-safe validation for ports, hosts, and other inputs
- AS/400-specific validation (library names)
- Clear, structured error messages
- Easy integration with Fiber handlers
- Comprehensive test coverage

All API handlers in 400Stream use this validation package to ensure data integrity and security before processing requests.
