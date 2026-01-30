package com.datasync.connector.exception;

import java.net.ConnectException;
import java.net.SocketTimeoutException;
import java.net.UnknownHostException;
import java.sql.SQLException;
import java.util.HashMap;
import java.util.Map;

/**
 * Translates technical exceptions into user-friendly error messages.
 */
public class ConnectionErrorHandler {

    public static class ConnectionError {
        private final String category;
        private final String message;
        private final String action;
        private final String technicalDetails;

        public ConnectionError(String category, String message, String action, String technicalDetails) {
            this.category = category;
            this.message = message;
            this.action = action;
            this.technicalDetails = technicalDetails;
        }

        public String getCategory() { return category; }
        public String getMessage() { return message; }
        public String getAction() { return action; }
        public String getTechnicalDetails() { return technicalDetails; }

        public Map<String, String> toMap() {
            Map<String, String> map = new HashMap<>();
            map.put("category", category);
            map.put("message", message);
            map.put("action", action);
            map.put("technical_details", technicalDetails);
            return map;
        }
    }

    /**
     * Translates an exception into a user-friendly error structure.
     */
    public static ConnectionError handleException(Throwable e, String host, String library) {
        // Unwrap nested exceptions to find root cause
        Throwable rootCause = getRootCause(e);
        String exceptionType = rootCause.getClass().getSimpleName();
        String exceptionMessage = rootCause.getMessage() != null ? rootCause.getMessage() : "";

        // Network - Host not found
        if (rootCause instanceof UnknownHostException) {
            return new ConnectionError(
                "network_unreachable",
                "Cannot find AS/400 system",
                "Verify the hostname '" + host + "' is correct. If using an IP address, ensure it's reachable from this network.",
                exceptionType + ": " + host
            );
        }

        // Network - Connection refused
        if (rootCause instanceof ConnectException ||
            exceptionMessage.toLowerCase().contains("connection refused")) {
            return new ConnectionError(
                "connection_refused",
                "AS/400 system refused connection",
                "Verify the port is open and the AS/400 system is accepting connections. The database service may not be running on " + host + ".",
                exceptionType + ": " + exceptionMessage
            );
        }

        // Network - Timeout
        if (rootCause instanceof SocketTimeoutException ||
            exceptionMessage.toLowerCase().contains("timed out") ||
            exceptionMessage.toLowerCase().contains("timeout")) {
            return new ConnectionError(
                "timeout",
                "Connection timed out",
                "The system took too long to respond. Check network connectivity, firewall rules, and whether the AS/400 is under heavy load.",
                "Connection timeout while attempting to reach " + host
            );
        }

        // SQL-based errors
        if (rootCause instanceof SQLException || e instanceof SQLException) {
            return handleSqlException(e instanceof SQLException ? (SQLException)e : (SQLException)rootCause,
                                       exceptionMessage, host, library);
        }

        // Check original exception message for SQL patterns too
        String originalMessage = e.getMessage() != null ? e.getMessage().toLowerCase() : "";

        // Authentication - Invalid credentials (from message patterns)
        if (originalMessage.contains("password") || originalMessage.contains("authentication") ||
            originalMessage.contains("authorization") || originalMessage.contains("not valid") ||
            originalMessage.contains("invalid credentials") || originalMessage.contains("logon")) {
            return new ConnectionError(
                "authentication_failed",
                "Invalid username or password",
                "Verify your username and password are correct. Check if the user profile is enabled and not expired on the AS/400.",
                "Authentication failed for connection to " + host
            );
        }

        // Security exception from JT400
        if (exceptionType.contains("Security") || exceptionType.contains("Authority") ||
            originalMessage.contains("security") || originalMessage.contains("authority")) {
            return new ConnectionError(
                "security_error",
                "Security or authority error",
                "Your user profile may not have the required permissions. Contact your AS/400 administrator.",
                exceptionType + ": " + exceptionMessage
            );
        }

        // Unknown error - provide full details
        return new ConnectionError(
            "unknown_error",
            "Connection test failed",
            "An unexpected error occurred. Review the technical details and verify all connection settings are correct.",
            exceptionType + ": " + (exceptionMessage.isEmpty() ? e.getMessage() : exceptionMessage)
        );
    }

    private static ConnectionError handleSqlException(SQLException e, String message, String host, String library) {
        String sqlMsg = message.toLowerCase();

        // Auth failure patterns
        if (sqlMsg.contains("password") || sqlMsg.contains("authentication") ||
            sqlMsg.contains("authorization") || sqlMsg.contains("invalid credentials") ||
            sqlMsg.contains("not valid") || sqlMsg.contains("logon")) {
            return new ConnectionError(
                "authentication_failed",
                "Invalid username or password",
                "Verify your username and password are correct. Check if the user profile is enabled and not expired on the AS/400.",
                "Authentication failed for connection to " + host
            );
        }

        // Library/schema not found
        if ((sqlMsg.contains("not found") || sqlMsg.contains("does not exist")) &&
            (sqlMsg.contains("library") || sqlMsg.contains("schema") || sqlMsg.contains("object"))) {
            return new ConnectionError(
                "library_not_found",
                "Library '" + library + "' not found",
                "The library does not exist on the AS/400 system. Verify the library name is correct and your user has access to it.",
                message
            );
        }

        // Permission denied
        if (sqlMsg.contains("not authorized") || sqlMsg.contains("permission") ||
            sqlMsg.contains("authority") || sqlMsg.contains("denied")) {
            return new ConnectionError(
                "permission_denied",
                "Permission denied",
                "Your AS/400 user profile does not have the required permissions. Contact your AS/400 administrator to grant access.",
                message
            );
        }

        // Connection not valid (connected but unusable)
        if (sqlMsg.contains("not valid") || sqlMsg.contains("invalid connection") ||
            sqlMsg.contains("connection is closed")) {
            return new ConnectionError(
                "connection_invalid",
                "Connection validation failed",
                "Connected to the system but the connection is not working properly. This may indicate JDBC driver or AS/400 configuration issues.",
                message
            );
        }

        // Generic SQL error with SQL state info
        String sqlState = e.getSQLState() != null ? e.getSQLState() : "unknown";
        return new ConnectionError(
            "database_error",
            "Database connection error",
            "An unexpected database error occurred. Review the technical details and verify your connection settings.",
            "SQLException (SQLState: " + sqlState + "): " + message
        );
    }

    /**
     * Gets the root cause of an exception chain.
     */
    private static Throwable getRootCause(Throwable e) {
        Throwable cause = e;
        while (cause.getCause() != null && cause.getCause() != cause) {
            cause = cause.getCause();
        }
        return cause;
    }
}
