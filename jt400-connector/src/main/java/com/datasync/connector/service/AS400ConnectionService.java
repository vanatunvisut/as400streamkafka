package com.datasync.connector.service;

import com.ibm.as400.access.AS400;
import com.ibm.as400.access.AS400JDBCDataSource;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.sql.Connection;
import java.sql.SQLException;
import java.util.Map;
import java.util.UUID;
import java.util.concurrent.ConcurrentHashMap;

/**
 * Manages JT400 connections to AS/400 systems.
 */
public class AS400ConnectionService {
    private static final Logger logger = LoggerFactory.getLogger(AS400ConnectionService.class);

    private final Map<UUID, ConnectionInfo> connections = new ConcurrentHashMap<>();

    /**
     * Internal connection info holder.
     */
    private static class ConnectionInfo {
        final AS400JDBCDataSource dataSource;
        final String library;

        ConnectionInfo(AS400JDBCDataSource dataSource, String library) {
            this.dataSource = dataSource;
            this.library = library;
        }
    }

    /**
     * Tests a connection to an AS/400 system.
     *
     * @param host     The AS/400 hostname
     * @param library  The library/schema name
     * @param username The username
     * @param password The password
     * @throws SQLException if the connection test fails
     */
    public void testConnection(String host, String library, String username, String password) throws SQLException {
        AS400JDBCDataSource dataSource = createDataSource(host, library, username, password);
        try (Connection conn = dataSource.getConnection()) {
            if (!conn.isValid(5)) {
                throw new SQLException("Connection test failed: connection is not valid");
            }
            logger.info("Connection test successful for host: {}, library: {}", host, library);
        }
    }

    /**
     * Gets or creates a connection for the given source ID.
     *
     * @param sourceId The source connection UUID
     * @param host     The AS/400 hostname
     * @param library  The library/schema name
     * @param username The username
     * @param password The password
     * @return A JDBC connection to the AS/400
     * @throws SQLException if connection fails
     */
    public Connection getConnection(UUID sourceId, String host, String library, String username, String password) throws SQLException {
        ConnectionInfo info = connections.computeIfAbsent(sourceId, id -> {
            AS400JDBCDataSource dataSource = createDataSource(host, library, username, password);
            logger.info("Created connection pool for source: {}", sourceId);
            return new ConnectionInfo(dataSource, library);
        });

        return info.dataSource.getConnection();
    }

    /**
     * Gets the library for a cached connection.
     *
     * @param sourceId The source connection UUID
     * @return The library name or null if not found
     */
    public String getLibrary(UUID sourceId) {
        ConnectionInfo info = connections.get(sourceId);
        return info != null ? info.library : null;
    }

    /**
     * Removes a connection from the cache.
     *
     * @param sourceId The source connection UUID
     */
    public void removeConnection(UUID sourceId) {
        connections.remove(sourceId);
        logger.info("Removed connection from cache: {}", sourceId);
    }

    /**
     * Closes all connections.
     */
    public void closeAll() {
        connections.clear();
        logger.info("All AS/400 connections closed");
    }

    /**
     * Creates a JT400 JDBC data source.
     */
    private AS400JDBCDataSource createDataSource(String host, String library, String username, String password) {
        AS400JDBCDataSource dataSource = new AS400JDBCDataSource();
        dataSource.setServerName(host);
        dataSource.setUser(username);
        dataSource.setPassword(password);

        // Set naming convention to SQL (uses . for schema separator)
        dataSource.setNaming("sql");

        // Set default library
        dataSource.setLibraries(library);

        // Enable translation for binary data
        dataSource.setTranslateBinary(true);

        // Set other connection properties for optimal performance
        dataSource.setExtendedDynamic(true);
        dataSource.setPackage("DSPKG");
        dataSource.setPackageLibrary(library);

        return dataSource;
    }
}
