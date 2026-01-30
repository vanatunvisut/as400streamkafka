package validation

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidator_Required(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"valid value", "test", false},
		{"empty string", "", true},
		{"whitespace only", "   ", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := New()
			v.Required("field", tt.value)
			assert.Equal(t, tt.wantErr, v.HasErrors())
		})
	}
}

func TestValidator_Port(t *testing.T) {
	tests := []struct {
		name    string
		port    int
		wantErr bool
	}{
		{"valid port 80", 80, false},
		{"valid port 8080", 8080, false},
		{"valid port 65535", 65535, false},
		{"invalid port 0", 0, true},
		{"invalid port -1", -1, true},
		{"invalid port 65536", 65536, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := New()
			v.Port("port", tt.port)
			assert.Equal(t, tt.wantErr, v.HasErrors())
		})
	}
}

func TestValidator_Host(t *testing.T) {
	tests := []struct {
		name    string
		host    string
		wantErr bool
	}{
		{"valid IP", "192.168.1.1", false},
		{"valid hostname", "example.com", false},
		{"valid FQDN", "server.example.com", false},
		{"localhost", "localhost", false},
		{"empty string", "", true},
		{"invalid hostname", "invalid..hostname", true},
		{"invalid chars", "host name", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := New()
			v.Host("host", tt.host)
			assert.Equal(t, tt.wantErr, v.HasErrors(), "errors: %v", v.Errors())
		})
	}
}

func TestValidator_DatabaseName(t *testing.T) {
	tests := []struct {
		name    string
		dbName  string
		wantErr bool
	}{
		{"valid name", "my_database", false},
		{"with hyphen", "my-database", false},
		{"alphanumeric", "db123", false},
		{"empty string", "", true},
		{"too long", "this_is_a_very_long_database_name_that_exceeds_the_maximum_allowed", true},
		{"invalid chars", "my database", true},
		{"special chars", "my$database", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := New()
			v.DatabaseName("database_name", tt.dbName)
			assert.Equal(t, tt.wantErr, v.HasErrors())
		})
	}
}

func TestValidator_TableName(t *testing.T) {
	tests := []struct {
		name      string
		tableName string
		wantErr   bool
	}{
		{"valid name", "users", false},
		{"with underscore", "user_accounts", false},
		{"alphanumeric", "table123", false},
		{"empty string", "", true},
		{"too long", "this_is_a_very_long_table_name_that_really_should_not_be_used_in_production_databases_because_it_exceeds_reasonable_length_limits_and_should_fail", true},
		{"with hyphen", "user-accounts", true}, // Hyphens not allowed in table names
		{"with space", "user accounts", true},
		{"special chars", "users$table", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := New()
			v.TableName("table_name", tt.tableName)
			assert.Equal(t, tt.wantErr, v.HasErrors())
		})
	}
}

func TestValidator_ColumnName(t *testing.T) {
	tests := []struct {
		name       string
		columnName string
		wantErr    bool
	}{
		{"valid name", "user_id", false},
		{"alphanumeric", "col123", false},
		{"empty string", "", true},
		{"too long", "this_column_name_is_way_too_long_and_should_be_rejected_by_validator", true},
		{"with hyphen", "user-id", true},
		{"with space", "user id", true},
		{"special chars", "user$id", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := New()
			v.ColumnName("column_name", tt.columnName)
			assert.Equal(t, tt.wantErr, v.HasErrors())
		})
	}
}

func TestValidator_LibraryName(t *testing.T) {
	tests := []struct {
		name    string
		library string
		wantErr bool
	}{
		{"valid library", "MYLIB", false},
		{"with underscore", "MY_LIB", false},
		{"with dollar", "MY$LIB", false},
		{"with at", "MY@LIB", false},
		{"alphanumeric", "LIB123", false},
		{"empty string", "", true},
		{"too long", "THISISWAYTOOLONG", true},
		{"starts with number", "1MYLIB", true},
		{"with hyphen", "MY-LIB", true},
		{"with space", "MY LIB", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := New()
			v.LibraryName("library", tt.library)
			assert.Equal(t, tt.wantErr, v.HasErrors())
		})
	}
}

func TestValidator_JobName(t *testing.T) {
	tests := []struct {
		name    string
		jobName string
		wantErr bool
	}{
		{"valid name", "My Job", false},
		{"with hyphen", "my-job", false},
		{"with underscore", "my_job", false},
		{"alphanumeric", "job123", false},
		{"empty string", "", true},
		{"too long", "this_is_a_very_long_job_name_that_exceeds_one_hundred_characters_and_should_be_rejected_by_the_validator_function", true},
		{"special chars", "my#job", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := New()
			v.JobName("job_name", tt.jobName)
			assert.Equal(t, tt.wantErr, v.HasErrors())
		})
	}
}

func TestValidator_SnapshotMode(t *testing.T) {
	tests := []struct {
		name    string
		mode    string
		wantErr bool
	}{
		{"initial", "initial", false},
		{"initial_only", "initial_only", false},
		{"never", "never", false},
		{"when_needed", "when_needed", false},
		{"schema_only", "schema_only", false},
		{"invalid mode", "always", true},
		{"empty string", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := New()
			v.SnapshotMode("snapshot_mode", tt.mode)
			assert.Equal(t, tt.wantErr, v.HasErrors())
		})
	}
}

func TestValidator_OneOf(t *testing.T) {
	allowed := []string{"postgresql", "mysql", "sqlserver"}

	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"valid postgresql", "postgresql", false},
		{"valid mysql", "mysql", false},
		{"valid sqlserver", "sqlserver", false},
		{"invalid value", "oracle", true},
		{"empty string", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := New()
			v.OneOf("db_type", tt.value, allowed)
			assert.Equal(t, tt.wantErr, v.HasErrors())
		})
	}
}

func TestValidator_MinMaxLength(t *testing.T) {
	v := New()

	// MinLength
	v.MinLength("short", "ab", 3)
	assert.True(t, v.HasErrors())

	v = New()
	v.MinLength("ok", "abc", 3)
	assert.False(t, v.HasErrors())

	// MaxLength
	v = New()
	v.MaxLength("long", "abcdef", 5)
	assert.True(t, v.HasErrors())

	v = New()
	v.MaxLength("ok", "abcd", 5)
	assert.False(t, v.HasErrors())
}

func TestValidator_MultipleErrors(t *testing.T) {
	v := New()
	v.Required("name", "")
	v.Port("port", 99999)
	v.TableName("table", "invalid table")

	assert.True(t, v.HasErrors())
	assert.Equal(t, 3, len(v.Errors()))
}

func TestValidationErrors_Error(t *testing.T) {
	v := New()
	v.AddError("field1", "error1")
	v.AddError("field2", "error2")

	errMsg := v.Errors().Error()
	assert.Contains(t, errMsg, "field1: error1")
	assert.Contains(t, errMsg, "field2: error2")
}

func TestValidator_DataType(t *testing.T) {
	tests := []struct {
		name     string
		dataType string
		wantErr  bool
	}{
		{"simple type", "VARCHAR", false},
		{"with size", "VARCHAR(255)", false},
		{"numeric", "DECIMAL(10,2)", false},
		{"empty string", "", false}, // Optional
		{"too long", "VERY_LONG_DATA_TYPE_NAME_THAT_EXCEEDS_THE_MAXIMUM_ALLOWED_LENGTH", true},
		{"invalid chars", "VARCHAR[255]", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := New()
			v.DataType("data_type", tt.dataType)
			assert.Equal(t, tt.wantErr, v.HasErrors())
		})
	}
}
