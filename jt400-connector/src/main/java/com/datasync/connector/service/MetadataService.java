package com.datasync.connector.service;

import com.datasync.connector.model.ColumnInfo;
import com.datasync.connector.model.SourceConnection;
import com.datasync.connector.model.TableInfo;
import com.datasync.connector.repository.SourceRepository;
import com.datasync.connector.util.EncryptionUtil;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.sql.Connection;
import java.sql.PreparedStatement;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.util.*;

/**
 * Service for querying AS/400 metadata using QSYS2 system catalog.
 */
public class MetadataService {
    private static final Logger logger = LoggerFactory.getLogger(MetadataService.class);

    private final SourceRepository sourceRepository;
    private final AS400ConnectionService connectionService;
    private final String encryptionKey;

    public MetadataService(SourceRepository sourceRepository, AS400ConnectionService connectionService, String encryptionKey) {
        this.sourceRepository = sourceRepository;
        this.connectionService = connectionService;
        this.encryptionKey = encryptionKey;
    }

    /**
     * Tests a connection by source ID.
     *
     * @param sourceId The source connection UUID
     * @throws Exception if test fails
     */
    public void testConnection(UUID sourceId) throws Exception {
        logger.debug("Testing connection for source: {}", sourceId);
        SourceConnection source = sourceRepository.getById(sourceId);
        if (source == null) {
            logger.warn("Source connection {} not found in database", sourceId);
            throw new IllegalArgumentException("Source connection not found: " + sourceId);
        }

        logger.debug("Retrieved source connection: {} (host: {}, library: {})", 
            source.getName(), source.getHost(), source.getLibrary());

        String password = EncryptionUtil.decrypt(source.getPasswordEncrypt(), encryptionKey);
        connectionService.testConnection(source.getHost(), source.getLibrary(), source.getUsername(), password);
    }

    /**
     * Lists all tables in the library for the given source connection.
     *
     * @param sourceId The source connection UUID
     * @return List of tables
     * @throws Exception if query fails
     */
    public List<TableInfo> listTables(UUID sourceId) throws Exception {
        SourceConnection source = sourceRepository.getById(sourceId);
        if (source == null) {
            throw new IllegalArgumentException("Source connection not found");
        }

        String password = EncryptionUtil.decrypt(source.getPasswordEncrypt(), encryptionKey);

        // Simple query - row count removed to avoid permission issues
        // Filter to only physical tables (T), exclude system catalog objects (SYS*)
        String query = """
            SELECT
                TABLE_NAME,
                TABLE_SCHEMA,
                TABLE_TYPE
            FROM QSYS2.SYSTABLES
            WHERE TABLE_SCHEMA = ?
              AND TABLE_TYPE = 'T'
              AND TABLE_NAME NOT LIKE 'SYS%'
            ORDER BY TABLE_NAME
            """;

        List<TableInfo> tables = new ArrayList<>();

        try (Connection conn = connectionService.getConnection(sourceId, source.getHost(), source.getLibrary(), source.getUsername(), password);
             PreparedStatement stmt = conn.prepareStatement(query)) {

            stmt.setString(1, source.getLibrary());

            try (ResultSet rs = stmt.executeQuery()) {
                while (rs.next()) {
                    TableInfo table = new TableInfo();
                    table.setName(rs.getString("TABLE_NAME"));
                    table.setLibrary(rs.getString("TABLE_SCHEMA"));
                    table.setType(rs.getString("TABLE_TYPE"));
                    table.setRowCount(0); // Row count not queried to minimize permissions
                    tables.add(table);
                }
            }
        }

        logger.info("Retrieved {} tables for source: {}", tables.size(), sourceId);
        return tables;
    }

    /**
     * Gets column information for a specific table.
     *
     * @param sourceId  The source connection UUID
     * @param tableName The table name
     * @return List of columns
     * @throws Exception if query fails
     */
    public List<ColumnInfo> getTableColumns(UUID sourceId, String tableName) throws Exception {
        SourceConnection source = sourceRepository.getById(sourceId);
        if (source == null) {
            throw new IllegalArgumentException("Source connection not found");
        }

        String password = EncryptionUtil.decrypt(source.getPasswordEncrypt(), encryptionKey);

        String columnQuery = """
            SELECT
                COLUMN_NAME,
                DATA_TYPE,
                COALESCE(CHARACTER_MAXIMUM_LENGTH, 0) AS CHAR_LENGTH,
                COALESCE(NUMERIC_PRECISION, 0) AS NUM_PRECISION,
                COALESCE(NUMERIC_SCALE, 0) AS NUM_SCALE,
                CASE WHEN IS_NULLABLE = 'Y' THEN 1 ELSE 0 END AS NULLABLE,
                ORDINAL_POSITION
            FROM QSYS2.SYSCOLUMNS
            WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
            ORDER BY ORDINAL_POSITION
            """;

        List<ColumnInfo> columns = new ArrayList<>();
        Map<String, Boolean> primaryKeys = new HashMap<>();

        try (Connection conn = connectionService.getConnection(sourceId, source.getHost(), source.getLibrary(), source.getUsername(), password)) {

            // Get primary key columns
            primaryKeys = getPrimaryKeyColumns(conn, source.getLibrary(), tableName);

            // Get column information
            try (PreparedStatement stmt = conn.prepareStatement(columnQuery)) {
                stmt.setString(1, source.getLibrary());
                stmt.setString(2, tableName);

                try (ResultSet rs = stmt.executeQuery()) {
                    while (rs.next()) {
                        ColumnInfo col = new ColumnInfo();
                        col.setName(rs.getString("COLUMN_NAME"));
                        col.setDataType(rs.getString("DATA_TYPE"));
                        col.setLength(rs.getInt("CHAR_LENGTH"));
                        col.setPrecision(rs.getInt("NUM_PRECISION"));
                        col.setScale(rs.getInt("NUM_SCALE"));
                        col.setNullable(rs.getInt("NULLABLE") == 1);
                        col.setPosition(rs.getInt("ORDINAL_POSITION"));
                        col.setPrimaryKey(primaryKeys.getOrDefault(col.getName(), false));
                        columns.add(col);
                    }
                }
            }
        }

        logger.info("Retrieved {} columns for table: {}.{}", columns.size(), source.getLibrary(), tableName);
        return columns;
    }

    /**
     * Gets the row count for a specific table.
     *
     * @param sourceId  The source connection UUID
     * @param tableName The table name
     * @return The number of rows in the table
     * @throws Exception if query fails
     */
    public long getTableRowCount(UUID sourceId, String tableName) throws Exception {
        SourceConnection source = sourceRepository.getById(sourceId);
        if (source == null) {
            throw new IllegalArgumentException("Source connection not found");
        }

        String password = EncryptionUtil.decrypt(source.getPasswordEncrypt(), encryptionKey);

        // Use COUNT(*) to get exact row count
        String query = "SELECT COUNT(*) FROM " + source.getLibrary() + "." + tableName;

        try (Connection conn = connectionService.getConnection(sourceId, source.getHost(), source.getLibrary(), source.getUsername(), password);
             PreparedStatement stmt = conn.prepareStatement(query);
             ResultSet rs = stmt.executeQuery()) {

            if (rs.next()) {
                long count = rs.getLong(1);
                logger.info("Retrieved row count {} for table: {}.{}", count, source.getLibrary(), tableName);
                return count;
            }
            return 0;
        }
    }

    /**
     * Gets primary key columns for a table.
     */
    private Map<String, Boolean> getPrimaryKeyColumns(Connection conn, String library, String tableName) {
        Map<String, Boolean> pkColumns = new HashMap<>();

        String pkQuery = """
            SELECT COLUMN_NAME
            FROM QSYS2.SYSCSTCOL
            WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? AND CONSTRAINT_TYPE = 'PRIMARY KEY'
            """;

        try (PreparedStatement stmt = conn.prepareStatement(pkQuery)) {
            stmt.setString(1, library);
            stmt.setString(2, tableName);

            try (ResultSet rs = stmt.executeQuery()) {
                while (rs.next()) {
                    pkColumns.put(rs.getString("COLUMN_NAME"), true);
                }
            }
        } catch (SQLException e) {
            // Primary key query may fail on some systems, log and continue
            logger.warn("Failed to get primary key columns for {}.{}: {}", library, tableName, e.getMessage());
        }

        return pkColumns;
    }

    /**
     * Extracts data from a table in batches.
     *
     * @param sourceId  The source connection UUID
     * @param tableName The table name
     * @param offset    The offset to start from
     * @param limit     The number of rows to fetch
     * @return List of rows (each row is a map of column name to value)
     * @throws Exception if query fails
     */
    public List<Map<String, Object>> extractTableData(UUID sourceId, String tableName, int offset, int limit) throws Exception {
        SourceConnection source = sourceRepository.getById(sourceId);
        if (source == null) {
            throw new IllegalArgumentException("Source connection not found");
        }

        String password = EncryptionUtil.decrypt(source.getPasswordEncrypt(), encryptionKey);

        // Build query with offset and limit
        // AS/400 uses OFFSET/FETCH NEXT for pagination
        String query = String.format(
            "SELECT * FROM %s.%s ORDER BY (SELECT NULL) OFFSET %d ROWS FETCH NEXT %d ROWS ONLY",
            source.getLibrary(), tableName, offset, limit
        );

        List<Map<String, Object>> rows = new ArrayList<>();

        try (Connection conn = connectionService.getConnection(sourceId, source.getHost(), source.getLibrary(), source.getUsername(), password);
             PreparedStatement stmt = conn.prepareStatement(query);
             ResultSet rs = stmt.executeQuery()) {

            int columnCount = rs.getMetaData().getColumnCount();

            while (rs.next()) {
                Map<String, Object> row = new LinkedHashMap<>();

                for (int i = 1; i <= columnCount; i++) {
                    String columnName = rs.getMetaData().getColumnName(i);
                    Object value = rs.getObject(i);
                    row.put(columnName, value);
                }

                rows.add(row);
            }
        }

        logger.debug("Extracted {} rows from table: {}.{} (offset: {}, limit: {})",
            rows.size(), source.getLibrary(), tableName, offset, limit);
        return rows;
    }
}
