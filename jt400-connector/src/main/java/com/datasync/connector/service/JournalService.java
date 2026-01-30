package com.datasync.connector.service;

import com.datasync.connector.model.JournalEntry;
import com.datasync.connector.model.JournalRequest;
import com.datasync.connector.model.SourceConnection;
import com.datasync.connector.repository.SourceRepository;
import com.datasync.connector.util.EncryptionUtil;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.sql.*;
import java.time.format.DateTimeFormatter;
import java.util.ArrayList;
import java.util.List;
import java.util.UUID;

/**
 * Service for reading AS/400 journal entries via QSYS2.JOURNAL_ENTRY_INFO.
 */
public class JournalService {
    private static final Logger logger = LoggerFactory.getLogger(JournalService.class);
    private static final DateTimeFormatter ISO_FORMATTER = DateTimeFormatter.ISO_OFFSET_DATE_TIME;

    private final SourceRepository sourceRepository;
    private final AS400ConnectionService connectionService;
    private final String encryptionKey;

    // Default limit for entries per request
    private static final int DEFAULT_LIMIT = 1000;
    private static final int MAX_LIMIT = 10000;

    public JournalService(SourceRepository sourceRepository, AS400ConnectionService connectionService, String encryptionKey) {
        this.sourceRepository = sourceRepository;
        this.connectionService = connectionService;
        this.encryptionKey = encryptionKey;
    }

    /**
     * Reads journal entries from AS/400 journal.
     *
     * @param sourceId The source connection UUID
     * @param request  Journal request parameters
     * @return List of journal entries
     * @throws Exception if query fails
     */
    public List<JournalEntry> readJournalEntries(UUID sourceId, JournalRequest request) throws Exception {
        SourceConnection source = sourceRepository.getById(sourceId);
        if (source == null) {
            throw new IllegalArgumentException("Source connection not found");
        }

        // Validate request
        if (request.getJournalName() == null || request.getJournalName().isEmpty()) {
            throw new IllegalArgumentException("journal_name is required");
        }
        if (request.getJournalLibrary() == null || request.getJournalLibrary().isEmpty()) {
            throw new IllegalArgumentException("journal_library is required");
        }

        String password = EncryptionUtil.decrypt(source.getPasswordEncrypt(), encryptionKey);

        // Build query
        String query = buildJournalQuery(request, source.getLibrary());
        int limit = request.getLimit() != null ? Math.min(request.getLimit(), MAX_LIMIT) : DEFAULT_LIMIT;

        List<JournalEntry> entries = new ArrayList<>();

        try (Connection conn = connectionService.getConnection(sourceId, source.getHost(), source.getLibrary(), source.getUsername(), password);
             PreparedStatement stmt = conn.prepareStatement(query)) {

            // Set query parameters
            setQueryParameters(stmt, request, limit);

            logger.debug("Executing journal query: {}", query);
            long startTime = System.currentTimeMillis();

            try (ResultSet rs = stmt.executeQuery()) {
                while (rs.next()) {
                    JournalEntry entry = mapResultSetToEntry(rs);
                    entries.add(entry);
                }
            }

            long duration = System.currentTimeMillis() - startTime;
            logger.info("Retrieved {} journal entries from {}/{} in {}ms (start_seq: {})",
                    entries.size(), request.getJournalLibrary(), request.getJournalName(),
                    duration, request.getStartSequence());
        }

        return entries;
    }

    /**
     * Builds the SQL query for reading journal entries.
     */
    private String buildJournalQuery(JournalRequest request, String defaultLibrary) {
        StringBuilder query = new StringBuilder();

        query.append("SELECT ");
        query.append("  JOURNAL_SEQUENCE_NUMBER, ");
        query.append("  ENTRY_TIMESTAMP, ");
        query.append("  JOURNAL_CODE, ");
        query.append("  JOURNAL_ENTRY_TYPE, ");
        query.append("  OBJECT_NAME, ");
        query.append("  OBJECT_LIBRARY, ");
        query.append("  OBJECT_TYPE, ");
        query.append("  USER_NAME, ");
        query.append("  JOB_NAME, ");
        query.append("  PROGRAM_NAME, ");
        query.append("  ENTRY_DATA, ");
        query.append("  NULL_VALUE_INDICATORS, ");
        query.append("  RELATIVE_RECORD_NUMBER ");
        query.append("FROM TABLE(QSYS2.DISPLAY_JOURNAL( ");
        query.append("  JOURNAL_NAME => ?, ");
        query.append("  JOURNAL_LIBRARY => ?");

        // Add starting sequence if provided
        if (request.getStartSequence() != null && request.getStartSequence() > 0) {
            query.append(", STARTING_SEQUENCE_NUMBER => ?");
        }

        query.append(")) ");

        // Build WHERE clause
        List<String> conditions = new ArrayList<>();

        // Filter by journal entry types for database operations
        // PT = Put (Insert), UP = Update (before image), UB = Update (after image), DL = Delete
        if (request.getEntryTypes() != null && !request.getEntryTypes().isEmpty()) {
            StringBuilder typeCondition = new StringBuilder("JOURNAL_ENTRY_TYPE IN (");
            for (int i = 0; i < request.getEntryTypes().size(); i++) {
                if (i > 0) typeCondition.append(", ");
                typeCondition.append("?");
            }
            typeCondition.append(")");
            conditions.add(typeCondition.toString());
        } else {
            // Default: only capture data changes
            conditions.add("JOURNAL_ENTRY_TYPE IN ('PT', 'UP', 'UB', 'DL')");
        }

        // Filter by library
        String library = request.getLibrary() != null ? request.getLibrary() : defaultLibrary;
        if (library != null && !library.isEmpty()) {
            conditions.add("OBJECT_LIBRARY = ?");
        }

        // Filter by object type (usually 'FILE' for tables)
        conditions.add("OBJECT_TYPE = '*FILE'");

        // Filter by specific tables if provided
        if (request.getTables() != null && !request.getTables().isEmpty()) {
            StringBuilder tableCondition = new StringBuilder("OBJECT_NAME IN (");
            for (int i = 0; i < request.getTables().size(); i++) {
                if (i > 0) tableCondition.append(", ");
                tableCondition.append("?");
            }
            tableCondition.append(")");
            conditions.add(tableCondition.toString());
        }

        if (!conditions.isEmpty()) {
            query.append("WHERE ");
            query.append(String.join(" AND ", conditions));
        }

        query.append(" ORDER BY JOURNAL_SEQUENCE_NUMBER ");
        query.append(" FETCH FIRST ? ROWS ONLY");

        return query.toString();
    }

    /**
     * Sets query parameters based on the request.
     */
    private void setQueryParameters(PreparedStatement stmt, JournalRequest request, int limit) throws SQLException {
        int paramIndex = 1;

        // Journal name and library (table function parameters)
        stmt.setString(paramIndex++, request.getJournalName());
        stmt.setString(paramIndex++, request.getJournalLibrary());

        // Starting sequence (optional table function parameter)
        if (request.getStartSequence() != null && request.getStartSequence() > 0) {
            stmt.setLong(paramIndex++, request.getStartSequence());
        }

        // Entry types filter (if custom types provided)
        if (request.getEntryTypes() != null && !request.getEntryTypes().isEmpty()) {
            for (String type : request.getEntryTypes()) {
                stmt.setString(paramIndex++, type);
            }
        }

        // Library filter
        String library = request.getLibrary();
        if (library != null && !library.isEmpty()) {
            stmt.setString(paramIndex++, library);
        }

        // Tables filter
        if (request.getTables() != null && !request.getTables().isEmpty()) {
            for (String table : request.getTables()) {
                stmt.setString(paramIndex++, table);
            }
        }

        // Limit
        stmt.setInt(paramIndex++, limit);
    }

    /**
     * Maps a ResultSet row to a JournalEntry object.
     */
    private JournalEntry mapResultSetToEntry(ResultSet rs) throws SQLException {
        JournalEntry entry = new JournalEntry();

        entry.setSequenceNumber(rs.getLong("JOURNAL_SEQUENCE_NUMBER"));

        // Format timestamp to ISO 8601
        Timestamp ts = rs.getTimestamp("ENTRY_TIMESTAMP");
        if (ts != null) {
            entry.setTimestamp(ts.toInstant().toString());
        }

        // Build entry type from journal code + entry type
        // Journal code: R = Database file, etc.
        // Entry type: PT, UP, UB, DL, etc.
        String journalCode = rs.getString("JOURNAL_CODE");
        String entryType = rs.getString("JOURNAL_ENTRY_TYPE");
        entry.setEntryType(entryType != null ? entryType.trim() : "");

        entry.setTableName(rs.getString("OBJECT_NAME") != null ? rs.getString("OBJECT_NAME").trim() : "");
        entry.setLibrary(rs.getString("OBJECT_LIBRARY") != null ? rs.getString("OBJECT_LIBRARY").trim() : "");
        entry.setObject(rs.getString("OBJECT_TYPE") != null ? rs.getString("OBJECT_TYPE").trim() : "");

        entry.setUser(rs.getString("USER_NAME") != null ? rs.getString("USER_NAME").trim() : "");
        entry.setJobName(rs.getString("JOB_NAME") != null ? rs.getString("JOB_NAME").trim() : "");
        entry.setProgramName(rs.getString("PROGRAM_NAME") != null ? rs.getString("PROGRAM_NAME").trim() : "");

        // Entry data (can be binary, so convert to hex string)
        byte[] entryData = rs.getBytes("ENTRY_DATA");
        if (entryData != null && entryData.length > 0) {
            entry.setEntryData(bytesToHex(entryData));
        }

        // Null indicators (can be binary)
        byte[] nullIndicators = rs.getBytes("NULL_VALUE_INDICATORS");
        if (nullIndicators != null && nullIndicators.length > 0) {
            entry.setNullIndicators(bytesToHex(nullIndicators));
        }

        Long rrn = rs.getLong("RELATIVE_RECORD_NUMBER");
        if (!rs.wasNull()) {
            entry.setRelativeRecordNumber(rrn);
        }

        return entry;
    }

    /**
     * Converts byte array to hex string.
     */
    private String bytesToHex(byte[] bytes) {
        StringBuilder sb = new StringBuilder();
        for (byte b : bytes) {
            sb.append(String.format("%02X", b));
        }
        return sb.toString();
    }
}
