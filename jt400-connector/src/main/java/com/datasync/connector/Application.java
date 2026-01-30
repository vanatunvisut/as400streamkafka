package com.datasync.connector;

import com.datasync.connector.exception.ConnectionErrorHandler;
import com.datasync.connector.model.ColumnInfo;
import com.datasync.connector.model.JournalEntry;
import com.datasync.connector.model.JournalRequest;
import com.datasync.connector.model.SourceConnection;
import com.datasync.connector.model.TableInfo;
import com.datasync.connector.repository.SourceRepository;
import com.datasync.connector.service.AS400ConnectionService;
import com.datasync.connector.service.JournalService;
import com.datasync.connector.service.MetadataService;
import io.javalin.Javalin;
import io.javalin.http.Context;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.UUID;

/**
 * Main application class for the JT400 AS/400 connector service.
 */
public class Application {
    private static final Logger logger = LoggerFactory.getLogger(Application.class);

    private final SourceRepository sourceRepository;
    private final AS400ConnectionService connectionService;
    private final MetadataService metadataService;
    private final JournalService journalService;
    private Javalin app;

    public Application(String databaseDsn, String encryptionKey) {
        this.sourceRepository = new SourceRepository(databaseDsn);
        this.connectionService = new AS400ConnectionService();
        this.metadataService = new MetadataService(sourceRepository, connectionService, encryptionKey);
        this.journalService = new JournalService(sourceRepository, connectionService, encryptionKey);
    }

    /**
     * Starts the HTTP server.
     *
     * @param port The port to listen on
     */
    public void start(int port) {
        app = Javalin.create(config -> {
            config.showJavalinBanner = false;
        });

        // Register routes
        registerRoutes();

        // Exception handler
        app.exception(Exception.class, (e, ctx) -> {
            logger.error("Request error: {}", e.getMessage(), e);
            sendError(ctx, e.getMessage());
        });

        app.start(port);
        logger.info("JT400 Connector HTTP server listening on port {}", port);
    }

    /**
     * Stops the HTTP server and cleans up resources.
     */
    public void stop() {
        if (app != null) {
            app.stop();
        }
        connectionService.closeAll();
        sourceRepository.close();
        logger.info("JT400 Connector stopped");
    }

    // Version to verify rebuild - change this when code changes
    private static final String VERSION = "2.2.0-journal-reader";

    /**
     * Registers HTTP routes.
     */
    private void registerRoutes() {
        // Test connection endpoint
        app.post("/internal/connector/sources/{id}/test", this::handleTestConnection);

        // List tables endpoint
        app.get("/internal/connector/sources/{id}/tables", this::handleListTables);

        // Get table columns endpoint
        app.get("/internal/connector/sources/{id}/tables/{table}/columns", this::handleGetTableColumns);

        // Get table row count endpoint
        app.get("/internal/connector/sources/{id}/tables/{table}/count", this::handleGetTableRowCount);

        // Read journal entries endpoint
        app.post("/internal/connector/sources/{id}/journal/read", this::handleReadJournalEntries);

        // Extract table data endpoint
        app.get("/internal/connector/sources/{id}/tables/{table}/data", this::handleExtractTableData);

        // Health check with version
        app.get("/health", ctx -> ctx.json(Map.of(
            "status", "ok",
            "version", VERSION
        )));
        
        // Diagnostic endpoint - test database connectivity
        app.get("/internal/connector/diagnostics", this::handleDiagnostics);
    }
    
    /**
     * Handles GET /internal/connector/diagnostics - diagnostic endpoint
     */
    private void handleDiagnostics(Context ctx) {
        Map<String, Object> diagnostics = new HashMap<>();
        diagnostics.put("version", VERSION);
        diagnostics.put("timestamp", System.currentTimeMillis());
        
        // Test database connectivity
        try {
            // Try to count source connections
            long count = countSourceConnections();
            diagnostics.put("database_connected", true);
            diagnostics.put("source_connections_count", count);
            diagnostics.put("database_status", "OK");
        } catch (Exception e) {
            diagnostics.put("database_connected", false);
            diagnostics.put("database_error", e.getMessage());
            if (e.getCause() != null) {
                diagnostics.put("database_error_cause", e.getCause().getMessage());
            }
        }
        
        // Check environment
        diagnostics.put("database_dsn_set", System.getenv("DATABASE_DSN") != null);
        diagnostics.put("encryption_key_set", System.getenv("ENCRYPTION_KEY") != null);
        
        ctx.json(diagnostics);
    }
    
    /**
     * Counts source connections in database for diagnostics.
     */
    private long countSourceConnections() {
        // This is a simple query to verify database connectivity
        try (var conn = sourceRepository.getDataSource().getConnection();
             var stmt = conn.prepareStatement("SELECT COUNT(*) FROM source_connections");
             var rs = stmt.executeQuery()) {
            if (rs.next()) {
                return rs.getLong(1);
            }
            return 0;
        } catch (Exception e) {
            throw new RuntimeException("Database query failed: " + e.getMessage(), e);
        }
    }

    /**
     * Handles POST /internal/connector/sources/:id/test
     */
    private void handleTestConnection(Context ctx) {
        String idStr = ctx.pathParam("id");
        if (idStr == null || idStr.isEmpty()) {
            ctx.status(400);
            sendError(ctx, "source ID is required");
            return;
        }

        UUID id;
        try {
            id = UUID.fromString(idStr);
        } catch (IllegalArgumentException e) {
            ctx.status(400);
            sendError(ctx, "invalid source ID format");
            return;
        }

        try {
            metadataService.testConnection(id);
            sendSuccess(ctx, "Connection test successful");
        } catch (IllegalArgumentException e) {
            ctx.status(404);
            sendError(ctx, e.getMessage());
        } catch (Exception e) {
            logger.error("Test connection failed for source {}: {}", id, e.getMessage(), e);

            // Get source info for context (if available)
            String host = "unknown";
            String library = "unknown";
            try {
                SourceConnection source = sourceRepository.getById(id);
                if (source != null) {
                    host = source.getHost();
                    library = source.getLibrary();
                }
            } catch (Exception ignored) {
                // Ignore - we'll use "unknown"
            }

            // Use ConnectionErrorHandler to translate the error
            ConnectionErrorHandler.ConnectionError error =
                ConnectionErrorHandler.handleException(e, host, library);

            ctx.status(500);
            sendStructuredError(ctx, error);
        }
    }

    /**
     * Handles GET /internal/connector/sources/:id/tables
     */
    private void handleListTables(Context ctx) {
        String idStr = ctx.pathParam("id");
        if (idStr == null || idStr.isEmpty()) {
            ctx.status(400);
            sendError(ctx, "source ID is required");
            return;
        }

        UUID id;
        try {
            id = UUID.fromString(idStr);
        } catch (IllegalArgumentException e) {
            ctx.status(400);
            sendError(ctx, "invalid source ID format");
            return;
        }

        try {
            List<TableInfo> tables = metadataService.listTables(id);
            sendSuccessData(ctx, tables);
        } catch (IllegalArgumentException e) {
            ctx.status(404);
            sendError(ctx, e.getMessage());
        } catch (RuntimeException e) {
            ctx.status(500);
            String errorMsg = e.getMessage();
            if (e.getCause() != null && e.getCause().getMessage() != null) {
                errorMsg += " (caused by: " + e.getCause().getMessage() + ")";
            }
            logger.error("List tables failed for source {}: {}", id, errorMsg, e);
            sendError(ctx, errorMsg);
        } catch (Exception e) {
            ctx.status(500);
            String errorMsg = e.getMessage();
            if (e.getCause() != null && e.getCause().getMessage() != null) {
                errorMsg += " (caused by: " + e.getCause().getMessage() + ")";
            }
            logger.error("List tables failed for source {}: {}", id, errorMsg, e);
            sendError(ctx, errorMsg);
        }
    }

    /**
     * Handles GET /internal/connector/sources/:id/tables/:table/columns
     */
    private void handleGetTableColumns(Context ctx) {
        String idStr = ctx.pathParam("id");
        String tableName = ctx.pathParam("table");

        if (idStr == null || idStr.isEmpty() || tableName == null || tableName.isEmpty()) {
            ctx.status(400);
            sendError(ctx, "source ID and table are required");
            return;
        }

        UUID id;
        try {
            id = UUID.fromString(idStr);
        } catch (IllegalArgumentException e) {
            ctx.status(400);
            sendError(ctx, "invalid source ID format");
            return;
        }

        try {
            List<ColumnInfo> columns = metadataService.getTableColumns(id, tableName);
            sendSuccessData(ctx, columns);
        } catch (IllegalArgumentException e) {
            ctx.status(404);
            sendError(ctx, e.getMessage());
        } catch (RuntimeException e) {
            ctx.status(500);
            String errorMsg = e.getMessage();
            if (e.getCause() != null && e.getCause().getMessage() != null) {
                errorMsg += " (caused by: " + e.getCause().getMessage() + ")";
            }
            logger.error("Get columns failed for source {} table {}: {}", id, tableName, errorMsg, e);
            sendError(ctx, errorMsg);
        } catch (Exception e) {
            ctx.status(500);
            String errorMsg = e.getMessage();
            if (e.getCause() != null && e.getCause().getMessage() != null) {
                errorMsg += " (caused by: " + e.getCause().getMessage() + ")";
            }
            logger.error("Get columns failed for source {} table {}: {}", id, tableName, errorMsg, e);
            sendError(ctx, errorMsg);
        }
    }

    /**
     * Handles GET /internal/connector/sources/:id/tables/:table/count
     */
    private void handleGetTableRowCount(Context ctx) {
        String idStr = ctx.pathParam("id");
        String tableName = ctx.pathParam("table");

        if (idStr == null || idStr.isEmpty() || tableName == null || tableName.isEmpty()) {
            ctx.status(400);
            sendError(ctx, "source ID and table are required");
            return;
        }

        UUID id;
        try {
            id = UUID.fromString(idStr);
        } catch (IllegalArgumentException e) {
            ctx.status(400);
            sendError(ctx, "invalid source ID format");
            return;
        }

        try {
            long rowCount = metadataService.getTableRowCount(id, tableName);
            Map<String, Object> data = new HashMap<>();
            data.put("table_name", tableName);
            data.put("row_count", rowCount);
            sendSuccessData(ctx, data);
        } catch (IllegalArgumentException e) {
            ctx.status(404);
            sendError(ctx, e.getMessage());
        } catch (RuntimeException e) {
            ctx.status(500);
            String errorMsg = e.getMessage();
            if (e.getCause() != null && e.getCause().getMessage() != null) {
                errorMsg += " (caused by: " + e.getCause().getMessage() + ")";
            }
            logger.error("Get row count failed for source {} table {}: {}", id, tableName, errorMsg, e);
            sendError(ctx, errorMsg);
        } catch (Exception e) {
            ctx.status(500);
            String errorMsg = e.getMessage();
            if (e.getCause() != null && e.getCause().getMessage() != null) {
                errorMsg += " (caused by: " + e.getCause().getMessage() + ")";
            }
            logger.error("Get row count failed for source {} table {}: {}", id, tableName, errorMsg, e);
            sendError(ctx, errorMsg);
        }
    }

    /**
     * Handles GET /internal/connector/sources/:id/tables/:table/data
     */
    private void handleExtractTableData(Context ctx) {
        String idStr = ctx.pathParam("id");
        String tableName = ctx.pathParam("table");

        if (idStr == null || idStr.isEmpty() || tableName == null || tableName.isEmpty()) {
            ctx.status(400);
            sendError(ctx, "source ID and table are required");
            return;
        }

        UUID id;
        try {
            id = UUID.fromString(idStr);
        } catch (IllegalArgumentException e) {
            ctx.status(400);
            sendError(ctx, "invalid source ID format");
            return;
        }

        // Parse query parameters
        int offset = 0;
        int limit = 1000; // default batch size

        try {
            String offsetStr = ctx.queryParam("offset");
            if (offsetStr != null && !offsetStr.isEmpty()) {
                offset = Integer.parseInt(offsetStr);
            }

            String limitStr = ctx.queryParam("limit");
            if (limitStr != null && !limitStr.isEmpty()) {
                limit = Integer.parseInt(limitStr);
            }
        } catch (NumberFormatException e) {
            ctx.status(400);
            sendError(ctx, "invalid offset or limit parameter");
            return;
        }

        try {
            List<Map<String, Object>> data = metadataService.extractTableData(id, tableName, offset, limit);
            sendSuccessData(ctx, data);
        } catch (IllegalArgumentException e) {
            ctx.status(404);
            sendError(ctx, e.getMessage());
        } catch (Exception e) {
            ctx.status(500);
            String errorMsg = e.getMessage();
            if (e.getCause() != null && e.getCause().getMessage() != null) {
                errorMsg += " (caused by: " + e.getCause().getMessage() + ")";
            }
            logger.error("Extract table data failed for source {} table {}: {}", id, tableName, errorMsg, e);
            sendError(ctx, errorMsg);
        }
    }

    /**
     * Handles POST /internal/connector/sources/:id/journal/read
     */
    private void handleReadJournalEntries(Context ctx) {
        String idStr = ctx.pathParam("id");
        if (idStr == null || idStr.isEmpty()) {
            ctx.status(400);
            sendError(ctx, "source ID is required");
            return;
        }

        UUID id;
        try {
            id = UUID.fromString(idStr);
        } catch (IllegalArgumentException e) {
            ctx.status(400);
            sendError(ctx, "invalid source ID format");
            return;
        }

        // Parse request body
        JournalRequest request;
        try {
            request = ctx.bodyAsClass(JournalRequest.class);
        } catch (Exception e) {
            ctx.status(400);
            sendError(ctx, "invalid request body: " + e.getMessage());
            return;
        }

        try {
            List<JournalEntry> entries = journalService.readJournalEntries(id, request);
            sendSuccessData(ctx, entries);
        } catch (IllegalArgumentException e) {
            ctx.status(404);
            sendError(ctx, e.getMessage());
        } catch (RuntimeException e) {
            ctx.status(500);
            String errorMsg = e.getMessage();
            if (e.getCause() != null && e.getCause().getMessage() != null) {
                errorMsg += " (caused by: " + e.getCause().getMessage() + ")";
            }
            logger.error("Read journal entries failed for source {}: {}", id, errorMsg, e);
            sendError(ctx, errorMsg);
        } catch (Exception e) {
            ctx.status(500);
            String errorMsg = e.getMessage();
            if (e.getCause() != null && e.getCause().getMessage() != null) {
                errorMsg += " (caused by: " + e.getCause().getMessage() + ")";
            }
            logger.error("Read journal entries failed for source {}: {}", id, errorMsg, e);
            sendError(ctx, errorMsg);
        }
    }

    /**
     * Sends a success response with message.
     */
    private void sendSuccess(Context ctx, String message) {
        Map<String, Object> response = new HashMap<>();
        response.put("success", true);
        response.put("message", message);
        ctx.json(response);
    }

    /**
     * Sends a success response with data.
     */
    private void sendSuccessData(Context ctx, Object data) {
        Map<String, Object> response = new HashMap<>();
        response.put("success", true);
        response.put("data", data);
        ctx.json(response);
    }

    /**
     * Sends an error response.
     */
    private void sendError(Context ctx, String error) {
        Map<String, Object> response = new HashMap<>();
        response.put("success", false);
        response.put("error", error);
        ctx.json(response);
    }

    /**
     * Sends a structured error response with category, message, action, and details.
     */
    private void sendStructuredError(Context ctx, ConnectionErrorHandler.ConnectionError error) {
        Map<String, Object> response = new HashMap<>();
        response.put("success", false);
        response.put("error", error.getMessage()); // Keep backward compatibility
        response.put("error_details", error.toMap());
        ctx.json(response);
    }

    /**
     * Main entry point.
     */
    public static void main(String[] args) {
        String databaseDsn = System.getenv("DATABASE_DSN");
        if (databaseDsn == null || databaseDsn.isEmpty()) {
            logger.error("DATABASE_DSN environment variable is required");
            System.exit(1);
        }

        String encryptionKey = System.getenv("ENCRYPTION_KEY");
        if (encryptionKey == null || encryptionKey.isEmpty()) {
            logger.error("ENCRYPTION_KEY environment variable is required");
            System.exit(1);
        }

        int port = 8082;
        String portStr = System.getenv("CONNECTOR_PORT");
        if (portStr != null && !portStr.isEmpty()) {
            try {
                port = Integer.parseInt(portStr);
            } catch (NumberFormatException e) {
                logger.warn("Invalid CONNECTOR_PORT, using default: {}", port);
            }
        }

        Application application = new Application(databaseDsn, encryptionKey);

        // Shutdown hook
        Runtime.getRuntime().addShutdownHook(new Thread(() -> {
            logger.info("Shutting down JT400 Connector...");
            application.stop();
        }));

        application.start(port);
    }
}
