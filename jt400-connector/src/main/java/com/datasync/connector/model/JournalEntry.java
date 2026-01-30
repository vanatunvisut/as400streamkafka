package com.datasync.connector.model;

import com.fasterxml.jackson.annotation.JsonProperty;

import java.util.Map;

/**
 * Represents a journal entry from AS/400 QSYS2.JOURNAL_ENTRY_INFO.
 */
public class JournalEntry {

    @JsonProperty("sequence_number")
    private long sequenceNumber;

    @JsonProperty("timestamp")
    private String timestamp; // ISO 8601 format

    @JsonProperty("entry_type")
    private String entryType; // PT, UP, DL, etc.

    @JsonProperty("table_name")
    private String tableName;

    @JsonProperty("library")
    private String library;

    @JsonProperty("object")
    private String object;

    @JsonProperty("user")
    private String user;

    @JsonProperty("job_name")
    private String jobName;

    @JsonProperty("program_name")
    private String programName;

    @JsonProperty("entry_data")
    private String entryData; // Raw entry data (may be hex or text)

    @JsonProperty("null_indicators")
    private String nullIndicators; // Null indicators for columns

    @JsonProperty("relative_record_number")
    private Long relativeRecordNumber;

    // Parsed column data (optional, requires schema)
    @JsonProperty("column_data")
    private Map<String, Object> columnData;

    public JournalEntry() {}

    public long getSequenceNumber() {
        return sequenceNumber;
    }

    public void setSequenceNumber(long sequenceNumber) {
        this.sequenceNumber = sequenceNumber;
    }

    public String getTimestamp() {
        return timestamp;
    }

    public void setTimestamp(String timestamp) {
        this.timestamp = timestamp;
    }

    public String getEntryType() {
        return entryType;
    }

    public void setEntryType(String entryType) {
        this.entryType = entryType;
    }

    public String getTableName() {
        return tableName;
    }

    public void setTableName(String tableName) {
        this.tableName = tableName;
    }

    public String getLibrary() {
        return library;
    }

    public void setLibrary(String library) {
        this.library = library;
    }

    public String getObject() {
        return object;
    }

    public void setObject(String object) {
        this.object = object;
    }

    public String getUser() {
        return user;
    }

    public void setUser(String user) {
        this.user = user;
    }

    public String getJobName() {
        return jobName;
    }

    public void setJobName(String jobName) {
        this.jobName = jobName;
    }

    public String getProgramName() {
        return programName;
    }

    public void setProgramName(String programName) {
        this.programName = programName;
    }

    public String getEntryData() {
        return entryData;
    }

    public void setEntryData(String entryData) {
        this.entryData = entryData;
    }

    public String getNullIndicators() {
        return nullIndicators;
    }

    public void setNullIndicators(String nullIndicators) {
        this.nullIndicators = nullIndicators;
    }

    public Long getRelativeRecordNumber() {
        return relativeRecordNumber;
    }

    public void setRelativeRecordNumber(Long relativeRecordNumber) {
        this.relativeRecordNumber = relativeRecordNumber;
    }

    public Map<String, Object> getColumnData() {
        return columnData;
    }

    public void setColumnData(Map<String, Object> columnData) {
        this.columnData = columnData;
    }
}
