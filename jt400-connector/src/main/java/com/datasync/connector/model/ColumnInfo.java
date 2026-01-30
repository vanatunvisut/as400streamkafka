package com.datasync.connector.model;

import com.fasterxml.jackson.annotation.JsonProperty;

/**
 * Represents information about a column in an AS/400 table.
 */
public class ColumnInfo {
    private String name;

    @JsonProperty("data_type")
    private String dataType;

    private int length;
    private int precision;
    private int scale;
    private boolean nullable;

    @JsonProperty("is_primary_key")
    private boolean isPrimaryKey;

    private int position;

    public ColumnInfo() {}

    public String getName() {
        return name;
    }

    public void setName(String name) {
        this.name = name;
    }

    public String getDataType() {
        return dataType;
    }

    public void setDataType(String dataType) {
        this.dataType = dataType;
    }

    public int getLength() {
        return length;
    }

    public void setLength(int length) {
        this.length = length;
    }

    public int getPrecision() {
        return precision;
    }

    public void setPrecision(int precision) {
        this.precision = precision;
    }

    public int getScale() {
        return scale;
    }

    public void setScale(int scale) {
        this.scale = scale;
    }

    public boolean isNullable() {
        return nullable;
    }

    public void setNullable(boolean nullable) {
        this.nullable = nullable;
    }

    public boolean isPrimaryKey() {
        return isPrimaryKey;
    }

    public void setPrimaryKey(boolean primaryKey) {
        isPrimaryKey = primaryKey;
    }

    public int getPosition() {
        return position;
    }

    public void setPosition(int position) {
        this.position = position;
    }
}
