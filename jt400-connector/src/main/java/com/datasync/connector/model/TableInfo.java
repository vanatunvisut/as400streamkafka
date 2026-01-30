package com.datasync.connector.model;

import com.fasterxml.jackson.annotation.JsonProperty;

/**
 * Represents information about a table in the AS/400.
 */
public class TableInfo {
    private String name;
    private String library;
    private String type;

    @JsonProperty("row_count")
    private long rowCount;

    @JsonProperty("create_date")
    private String createDate;

    public TableInfo() {}

    public TableInfo(String name, String library, String type, long rowCount) {
        this.name = name;
        this.library = library;
        this.type = type;
        this.rowCount = rowCount;
    }

    public String getName() {
        return name;
    }

    public void setName(String name) {
        this.name = name;
    }

    public String getLibrary() {
        return library;
    }

    public void setLibrary(String library) {
        this.library = library;
    }

    public String getType() {
        return type;
    }

    public void setType(String type) {
        this.type = type;
    }

    public long getRowCount() {
        return rowCount;
    }

    public void setRowCount(long rowCount) {
        this.rowCount = rowCount;
    }

    public String getCreateDate() {
        return createDate;
    }

    public void setCreateDate(String createDate) {
        this.createDate = createDate;
    }
}
