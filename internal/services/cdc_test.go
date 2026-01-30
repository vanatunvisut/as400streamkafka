package services

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Test helper functions that don't require mocking

func TestParseTables_JSONFormat(t *testing.T) {
	tables := parseTables(`["TABLE1","TABLE2","TABLE3"]`)
	assert.Len(t, tables, 3)
	assert.Equal(t, "TABLE1", tables[0])
	assert.Equal(t, "TABLE2", tables[1])
	assert.Equal(t, "TABLE3", tables[2])
}

func TestParseTables_EmptyString(t *testing.T) {
	tables := parseTables("")
	assert.Nil(t, tables)
}

func TestParseTables_InvalidJSON_FallbackParsing(t *testing.T) {
	tables := parseTables("[TABLE1, TABLE2, TABLE3]")
	assert.Len(t, tables, 3)
	assert.Equal(t, "TABLE1", tables[0])
	assert.Equal(t, "TABLE2", tables[1])
	assert.Equal(t, "TABLE3", tables[2])
}

func TestParseTables_WithQuotes(t *testing.T) {
	tables := parseTables(`["TABLE1", "TABLE2"]`)
	assert.Len(t, tables, 2)
	assert.Equal(t, "TABLE1", tables[0])
	assert.Equal(t, "TABLE2", tables[1])
}

func TestParseTables_SingleTable(t *testing.T) {
	tables := parseTables(`["SINGLE_TABLE"]`)
	assert.Len(t, tables, 1)
	assert.Equal(t, "SINGLE_TABLE", tables[0])
}

func TestParseTables_Whitespace(t *testing.T) {
	tables := parseTables(`  ["TABLE1"  ,  "TABLE2"]  `)
	assert.Len(t, tables, 2)
	assert.Equal(t, "TABLE1", tables[0])
	assert.Equal(t, "TABLE2", tables[1])
}

// Test CreateJobInput structure
func TestCreateJobInput_Marshaling(t *testing.T) {
	input := CreateJobInput{
		Name:               "Test Job",
		SnapshotMode:       "initial",
		JournalName:        "QSQJRN",
		JournalLibrary:     "QSYS",
	}

	data, err := json.Marshal(input)
	assert.NoError(t, err)
	assert.NotEmpty(t, data)

	var decoded CreateJobInput
	err = json.Unmarshal(data, &decoded)
	assert.NoError(t, err)
	assert.Equal(t, "Test Job", decoded.Name)
	assert.Equal(t, "initial", decoded.SnapshotMode)
}

// Integration-style tests would go here
// NOTE: These require actual database and Debezium setup
// They should be marked with build tags or skipped in unit test runs

/*
func TestCDCService_Integration_CreateAndStartJob(t *testing.T) {
	// This would be an integration test requiring:
	// - Real database connection
	// - Kafka Connect running
	// - Test data setup
	t.Skip("Integration test - requires external services")
}
*/
