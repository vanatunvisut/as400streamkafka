package com.datasync.connector.model;

import com.fasterxml.jackson.annotation.JsonProperty;

import java.util.List;

/**
 * Request parameters for journal entry reading.
 */
public class JournalRequest {

    @JsonProperty("journal_name")
    private String journalName;

    @JsonProperty("journal_library")
    private String journalLibrary;

    @JsonProperty("start_sequence")
    private Long startSequence;

    @JsonProperty("tables")
    private List<String> tables; // Optional filter by table names

    @JsonProperty("library")
    private String library; // Filter by library

    @JsonProperty("limit")
    private Integer limit; // Max entries to return (default 1000)

    @JsonProperty("entry_types")
    private List<String> entryTypes; // Optional filter: PT, UP, DL, etc.

    public JournalRequest() {}

    public String getJournalName() {
        return journalName;
    }

    public void setJournalName(String journalName) {
        this.journalName = journalName;
    }

    public String getJournalLibrary() {
        return journalLibrary;
    }

    public void setJournalLibrary(String journalLibrary) {
        this.journalLibrary = journalLibrary;
    }

    public Long getStartSequence() {
        return startSequence;
    }

    public void setStartSequence(Long startSequence) {
        this.startSequence = startSequence;
    }

    public List<String> getTables() {
        return tables;
    }

    public void setTables(List<String> tables) {
        this.tables = tables;
    }

    public String getLibrary() {
        return library;
    }

    public void setLibrary(String library) {
        this.library = library;
    }

    public Integer getLimit() {
        return limit;
    }

    public void setLimit(Integer limit) {
        this.limit = limit;
    }

    public List<String> getEntryTypes() {
        return entryTypes;
    }

    public void setEntryTypes(List<String> entryTypes) {
        this.entryTypes = entryTypes;
    }
}
