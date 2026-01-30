package com.datasync.connector.repository;

import com.datasync.connector.model.SourceConnection;
import com.zaxxer.hikari.HikariConfig;
import com.zaxxer.hikari.HikariDataSource;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.sql.Connection;
import java.sql.PreparedStatement;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.util.UUID;

/**
 * Repository for accessing source connection data from PostgreSQL.
 */
public class SourceRepository {
    private static final Logger logger = LoggerFactory.getLogger(SourceRepository.class);

    private final HikariDataSource dataSource;

    public SourceRepository(String jdbcUrl) {
        HikariConfig config = new HikariConfig();
        config.setJdbcUrl(jdbcUrl);
        config.setMaximumPoolSize(5);
        config.setMinimumIdle(1);
        config.setConnectionTimeout(30000);
        config.setIdleTimeout(600000);
        config.setMaxLifetime(1800000);

        try {
            this.dataSource = new HikariDataSource(config);
            // Test connection immediately
            try (Connection conn = dataSource.getConnection()) {
                logger.info("PostgreSQL connection pool initialized and tested successfully");
            }
        } catch (Exception e) {
            logger.error("Failed to initialize PostgreSQL connection pool: {}", e.getMessage(), e);
            throw new RuntimeException("Cannot connect to database: " + e.getMessage(), e);
        }
    }

    /**
     * Gets a source connection by ID.
     *
     * @param id The source connection UUID
     * @return The source connection or null if not found
     */
    public SourceConnection getById(UUID id) {
        logger.info("Looking up source connection: {}", id);
        
        // Use explicit cast to UUID for PostgreSQL compatibility
        String query = """
            SELECT id, name, host, port, library, username, password_encrypted, status
            FROM source_connections
            WHERE id = ?::uuid
            """;

        try (Connection conn = dataSource.getConnection();
             PreparedStatement stmt = conn.prepareStatement(query)) {

            // Use string representation for better compatibility
            stmt.setString(1, id.toString());
            
            logger.debug("Executing query for source connection: {}", id);

            try (ResultSet rs = stmt.executeQuery()) {
                if (rs.next()) {
                    logger.info("Found source connection: {}", id);
                    SourceConnection source = new SourceConnection();
                    source.setId(UUID.fromString(rs.getString("id")));
                    source.setName(rs.getString("name"));
                    source.setHost(rs.getString("host"));
                    source.setPort(rs.getInt("port"));
                    source.setLibrary(rs.getString("library"));
                    source.setUsername(rs.getString("username"));
                    source.setPasswordEncrypt(rs.getString("password_encrypted"));
                    // Map status to active (status = 'online' means active)
                    String status = rs.getString("status");
                    source.setActive(status != null && ("online".equalsIgnoreCase(status) || "connected".equalsIgnoreCase(status)));
                    logger.info("Successfully retrieved source connection: {} (host: {})", source.getName(), source.getHost());
                    return source;
                } else {
                    logger.warn("Source connection {} not found in database (no rows returned)", id);
                }
            }
        } catch (SQLException e) {
            String sqlState = e.getSQLState() != null ? e.getSQLState() : "unknown";
            int errorCode = e.getErrorCode();
            String message = e.getMessage() != null ? e.getMessage() : "no message";
            
            logger.error("SQL Error getting source connection {}: SQLState={}, ErrorCode={}, Message={}", 
                id, sqlState, errorCode, message, e);
            
            // Build detailed error message
            String errorMsg = String.format("Database error (SQLState: %s, Code: %d): %s", 
                sqlState, errorCode, message);
            
            throw new RuntimeException(errorMsg, e);
        } catch (Exception e) {
            logger.error("Unexpected error getting source connection {}: {}", id, e.getMessage(), e);
            throw new RuntimeException("Unexpected error: " + e.getClass().getSimpleName() + " - " + e.getMessage(), e);
        }

        return null;
    }

    /**
     * Gets the data source for diagnostic purposes.
     */
    public HikariDataSource getDataSource() {
        return dataSource;
    }

    /**
     * Closes the connection pool.
     */
    public void close() {
        if (dataSource != null && !dataSource.isClosed()) {
            dataSource.close();
            logger.info("PostgreSQL connection pool closed");
        }
    }
}
