package validation

import (
	"fmt"
	"net"
	"regexp"
	"strings"
	"unicode"
)

// ValidationError represents a validation error with field and message
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationErrors is a collection of validation errors
type ValidationErrors []ValidationError

// Error implements the error interface
func (v ValidationErrors) Error() string {
	if len(v) == 0 {
		return "validation failed"
	}
	var messages []string
	for _, err := range v {
		messages = append(messages, fmt.Sprintf("%s: %s", err.Field, err.Message))
	}
	return strings.Join(messages, "; ")
}

// Validator provides validation methods
type Validator struct {
	errors ValidationErrors
}

// New creates a new validator
func New() *Validator {
	return &Validator{
		errors: make(ValidationErrors, 0),
	}
}

// AddError adds a validation error
func (v *Validator) AddError(field, message string) {
	v.errors = append(v.errors, ValidationError{
		Field:   field,
		Message: message,
	})
}

// HasErrors returns true if there are validation errors
func (v *Validator) HasErrors() bool {
	return len(v.errors) > 0
}

// Errors returns all validation errors
func (v *Validator) Errors() ValidationErrors {
	return v.errors
}

// Required validates that a string field is not empty
func (v *Validator) Required(field, value string, description ...string) {
	if strings.TrimSpace(value) == "" {
		if len(description) > 0 {
			v.AddError(field, fmt.Sprintf("%s is required", description[0]))
		} else {
			v.AddError(field, "is required")
		}
	}
}

// MinLength validates minimum string length
func (v *Validator) MinLength(field, value string, min int) {
	if len(value) < min {
		v.AddError(field, fmt.Sprintf("must be at least %d characters", min))
	}
}

// MaxLength validates maximum string length
func (v *Validator) MaxLength(field, value string, max int) {
	if len(value) > max {
		v.AddError(field, fmt.Sprintf("must be at most %d characters", max))
	}
}

// IntRange validates that an integer is within a range
func (v *Validator) IntRange(field string, value, min, max int) {
	if value < min || value > max {
		v.AddError(field, fmt.Sprintf("must be between %d and %d", min, max))
	}
}

// Port validates that a port number is valid (1-65535)
func (v *Validator) Port(field string, port int) {
	v.IntRange(field, port, 1, 65535)
}

// Host validates a hostname or IP address
func (v *Validator) Host(field, host string) {
	if host == "" {
		v.AddError(field, "is required")
		return
	}

	// Check if it's a valid IP address
	if ip := net.ParseIP(host); ip != nil {
		return
	}

	// Check if it's a valid hostname
	if !isValidHostname(host) {
		v.AddError(field, "must be a valid hostname or IP address")
	}
}

// isValidHostname checks if a string is a valid hostname
func isValidHostname(hostname string) bool {
	if len(hostname) == 0 || len(hostname) > 253 {
		return false
	}

	// Hostname pattern: alphanumeric, hyphens, dots
	// Cannot start/end with hyphen or dot
	pattern := `^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`
	matched, _ := regexp.MatchString(pattern, hostname)
	return matched
}

// OneOf validates that a value is one of the allowed values
func (v *Validator) OneOf(field, value string, allowed []string) {
	for _, a := range allowed {
		if value == a {
			return
		}
	}
	v.AddError(field, fmt.Sprintf("must be one of: %s", strings.Join(allowed, ", ")))
}

// DatabaseName validates a database name
// Prevents SQL injection by allowing only alphanumeric, underscore, hyphen
func (v *Validator) DatabaseName(field, name string) {
	if name == "" {
		v.AddError(field, "is required")
		return
	}

	if len(name) > 64 {
		v.AddError(field, "must be at most 64 characters")
		return
	}

	// Allow alphanumeric, underscore, hyphen only
	if !isValidIdentifier(name) {
		v.AddError(field, "must contain only alphanumeric characters, underscores, and hyphens")
	}
}

// TableName validates a table name
// Prevents SQL injection by allowing only alphanumeric, underscore
func (v *Validator) TableName(field, name string) {
	if name == "" {
		v.AddError(field, "is required")
		return
	}

	if len(name) > 128 {
		v.AddError(field, "must be at most 128 characters")
		return
	}

	// Allow alphanumeric and underscore only
	// More strict than database names
	if !isValidTableName(name) {
		v.AddError(field, "must contain only alphanumeric characters and underscores")
	}
}

// ColumnName validates a column name
// Prevents SQL injection by allowing only alphanumeric, underscore
func (v *Validator) ColumnName(field, name string) {
	if name == "" {
		v.AddError(field, "is required")
		return
	}

	if len(name) > 64 {
		v.AddError(field, "must be at most 64 characters")
		return
	}

	// Allow alphanumeric and underscore only
	if !isValidTableName(name) {
		v.AddError(field, "must contain only alphanumeric characters and underscores")
	}
}

// LibraryName validates an AS/400 library name
// AS/400 library names are max 10 chars, alphanumeric
func (v *Validator) LibraryName(field, name string) {
	if name == "" {
		v.AddError(field, "is required")
		return
	}

	if len(name) > 10 {
		v.AddError(field, "must be at most 10 characters")
		return
	}

	// AS/400 library names: alphanumeric, dollar, underscore, at symbol
	// Must start with letter
	if !isValidAS400Library(name) {
		v.AddError(field, "must start with a letter and contain only alphanumeric characters, dollar signs, underscores, or at symbols")
	}
}

// JobName validates a job name
func (v *Validator) JobName(field, name string) {
	if name == "" {
		v.AddError(field, "is required")
		return
	}

	if len(name) > 100 {
		v.AddError(field, "must be at most 100 characters")
		return
	}

	// Allow more flexibility for job names: alphanumeric, space, hyphen, underscore
	if !isValidJobName(name) {
		v.AddError(field, "must contain only alphanumeric characters, spaces, hyphens, and underscores")
	}
}

// ConnectionName validates a connection name
func (v *Validator) ConnectionName(field, name string) {
	v.JobName(field, name) // Same rules as job names
}

// MappingName validates a mapping name
func (v *Validator) MappingName(field, name string) {
	v.JobName(field, name) // Same rules as job names
}

// isValidIdentifier checks if string contains only alphanumeric, underscore, hyphen
func isValidIdentifier(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '-' {
			return false
		}
	}
	return true
}

// isValidTableName checks if string contains only alphanumeric and underscore
func isValidTableName(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			return false
		}
	}
	return true
}

// isValidAS400Library checks AS/400 library name format
func isValidAS400Library(s string) bool {
	if len(s) == 0 {
		return false
	}

	// Must start with letter
	if !unicode.IsLetter(rune(s[0])) {
		return false
	}

	// Rest can be alphanumeric, dollar, underscore, at symbol
	for _, r := range s[1:] {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '$' && r != '_' && r != '@' {
			return false
		}
	}
	return true
}

// isValidJobName checks job name format
func isValidJobName(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != ' ' && r != '-' && r != '_' {
			return false
		}
	}
	return true
}

// SnapshotMode validates CDC snapshot mode
func (v *Validator) SnapshotMode(field, mode string) {
	allowed := []string{"initial", "initial_only", "never", "when_needed", "schema_only"}
	v.OneOf(field, mode, allowed)
}

// DataType validates a data type string
func (v *Validator) DataType(field, dataType string) {
	if dataType == "" {
		return // Optional in some cases
	}

	if len(dataType) > 50 {
		v.AddError(field, "must be at most 50 characters")
		return
	}

	// Allow alphanumeric, underscore, parentheses for types like VARCHAR(255)
	if !isValidDataType(dataType) {
		v.AddError(field, "must be a valid data type")
	}
}

// isValidDataType checks data type format
func isValidDataType(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '(' && r != ')' && r != ',' && r != ' ' {
			return false
		}
	}
	return true
}

// Username validates a username
func (v *Validator) Username(field, username string) {
	if username == "" {
		v.AddError(field, "is required")
		return
	}

	if len(username) > 64 {
		v.AddError(field, "must be at most 64 characters")
	}
}

// Password validates a password
func (v *Validator) Password(field, password string) {
	if password == "" {
		v.AddError(field, "is required")
		return
	}

	if len(password) > 256 {
		v.AddError(field, "must be at most 256 characters")
	}
}

// NotEmpty validates that a slice is not empty
func (v *Validator) NotEmpty(field string, slice interface{}) {
	switch s := slice.(type) {
	case []string:
		if len(s) == 0 {
			v.AddError(field, "must not be empty")
		}
	case []interface{}:
		if len(s) == 0 {
			v.AddError(field, "must not be empty")
		}
	}
}

// KafkaTopic validates a Kafka topic name
// Kafka topics can contain alphanumeric characters, dots, underscores, and hyphens
func (v *Validator) KafkaTopic(field, topic string) {
	if topic == "" {
		v.AddError(field, "is required")
		return
	}

	if len(topic) > 255 {
		v.AddError(field, "must be at most 255 characters")
		return
	}

	if !isValidKafkaTopic(topic) {
		v.AddError(field, "must contain only alphanumeric characters, dots, underscores, or hyphens")
	}
}

// isValidKafkaTopic checks if string is a valid Kafka topic name
func isValidKafkaTopic(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '.' && r != '_' && r != '-' {
			return false
		}
	}
	return true
}
