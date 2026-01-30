# 400Stream Troubleshooting Guide

## Login Issues

### Error: "Failed to fetch" or "Cannot connect to server"

This error means the frontend cannot reach the API server. Follow these steps:

#### 1. Check if API Server is Running

```bash
# Test if API is accessible
curl http://localhost:8080/health

# Should return: {"status":"ok"}
```

If it fails, start the API server:

```bash
# From project root
make run-api

# Or manually:
go run cmd/api/main.go
```

#### 2. Check if Database is Running

The API server needs PostgreSQL to be running:

```bash
# Start PostgreSQL (if using Docker)
docker compose up -d postgres

# Wait for it to be ready
docker compose ps postgres
```

#### 3. Verify Database Migrations

Make sure migrations are applied:

```bash
make db-migrate

# Or manually:
go run cmd/migrate/main.go up
```

#### 4. Check Frontend Dev Server

The frontend should proxy `/api` requests to `http://localhost:8080`:

```bash
cd web
npm run dev
```

The frontend will be available at `http://localhost:5173`

#### 5. Verify Proxy Configuration

Check `web/vite.config.ts` has:

```typescript
proxy: {
  '/api': {
    target: 'http://localhost:8080',
    changeOrigin: true
  }
}
```

### Error: "Invalid email or password"

#### Correct Default Credentials

- **Email:** `admin@400stream.local`
- **Password:** `admin123` (NOT `admin1234` or `password`)

#### If Password Doesn't Work

1. Check if the user exists in the database:

```bash
# Connect to PostgreSQL
docker compose exec postgres psql -U datasync -d datasync

# Check users
SELECT email, name, role, is_active FROM users;
```

2. If user doesn't exist, run migrations:

```bash
make db-migrate
```

The `db/init.sql` script creates the default admin user.

3. If you need to reset the password, you can update it directly:

```sql
-- Generate new password hash (use bcrypt)
-- For password "admin123", the hash is:
UPDATE users 
SET password_hash = '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZRGdjGj/n3.Q/XBnGVmWMBDgNOx0a'
WHERE email = 'admin@400stream.local';
```

## Common Issues

### Port Already in Use

If port 8080 is already in use:

```bash
# Find what's using port 8080
lsof -i :8080

# Kill the process or change port in config.yaml
```

### Database Connection Failed

Check `config.yaml`:

```yaml
database:
  driver: "postgres"
  dsn: "postgres://datasync:datasync@postgres:5432/datasync?sslmode=disable"
```

For local development, you might need:

```yaml
database:
  driver: "postgres"
  dsn: "postgres://datasync:datasync@localhost:5432/datasync?sslmode=disable"
```

### CORS Errors

CORS is configured with specific allowed origins. If you see CORS errors:

1. Check `config.yaml` for allowed origins:
   ```yaml
   cors:
     allowed_origins:
       - "http://localhost:3000"
       - "http://localhost:5173"
       - "http://127.0.0.1:3000"
       - "http://127.0.0.1:5173"
     allow_credentials: false
   ```

2. For development, these localhost origins are allowed by default
3. For production, set `ENV=production` and configure specific origins
4. Make sure you're accessing the frontend through the dev server (not file://)
5. Check browser console for specific CORS error messages

#### Adding Custom Origins

To add additional allowed origins:

```yaml
cors:
  allowed_origins:
    - "http://localhost:5173"
    - "https://your-custom-domain.com"
```

Or via environment variable:
```bash
export CORS_ALLOWED_ORIGINS="http://localhost:5173,https://your-domain.com"
```

## Quick Health Check

Run these commands to verify everything is working:

```bash
# 1. Check API health
curl http://localhost:8080/health

# 2. Test login endpoint
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@400stream.local","password":"admin123"}'

# 3. Check database
docker compose exec postgres psql -U datasync -d datasync -c "SELECT COUNT(*) FROM users;"

# 4. Check frontend
curl http://localhost:5173
```

## Connector Issues

### Error: "Failed to get source connection" or "connector test error"

**IMPORTANT:** If you still see this error after the fix, the connector likely needs to be **rebuilt**.

This error means the JT400 connector service cannot:
1. Connect to PostgreSQL to retrieve source connection data
2. The connector service is not running
3. **The connector was not rebuilt with the latest fixes**

#### Solution 0: Rebuild the Connector (IMPORTANT!)

**If you just applied the fixes, you MUST rebuild the connector:**

```bash
cd jt400-connector
mvn clean package -DskipTests
```

This rebuilds the JAR with the fixed column names. Without rebuilding, the old code is still running.

#### Solution 1: Start the Connector Service

The connector must be running on port 8082. For local development:

```bash
# Option 1: Using the script
./scripts/start-connector.sh

# Option 2: Using Make
make connector-build  # Build first if needed
make connector-run

# Option 3: Manual
cd jt400-connector
export DATABASE_DSN="jdbc:postgresql://localhost:5432/datasync?user=datasync&password=datasync"
export ENCRYPTION_KEY="0123456789abcdef0123456789abcdef"
export CONNECTOR_PORT="8082"
mvn clean package -DskipTests  # Build if needed
java -jar target/jt400-connector-1.0.0.jar
```

#### Solution 2: Check Database Connection

The connector needs to connect to PostgreSQL. Verify:

```bash
# Check if PostgreSQL is running
docker compose ps postgres
# or
psql -h localhost -U datasync -d datasync -c "SELECT 1;"

# Check DATABASE_DSN format
# Should be: jdbc:postgresql://localhost:5432/datasync?user=datasync&password=datasync
# For Docker: jdbc:postgresql://postgres:5432/datasync?user=datasync&password=datasync
```

#### Solution 3: Check Connector is Accessible

```bash
# Test connector health
curl http://localhost:8082/health

# Should return: {"status":"ok"}
```

#### Solution 4: Set CONNECTOR_BASE_URL

If running locally, make sure the API knows where the connector is:

```bash
# For local development
export CONNECTOR_BASE_URL="http://localhost:8082"

# Then start API server
make run-api
```

The connector client will automatically use `localhost:8082` when running locally (not in Docker).

#### Solution 5: Run Diagnostic Script

Use the diagnostic script to identify the issue:

```bash
./scripts/diagnose-connector.sh
```

This will check:
- Connector status
- PostgreSQL connectivity
- Database schema
- Environment variables
- API server status

### Rate Limiting Errors (429 Too Many Requests)

If you receive "Too Many Requests" errors:

1. **Auth endpoints** (login, refresh): Limited to 5 requests per minute
2. **API endpoints**: Limited to 100 requests per minute
3. **Health check**: No limit

#### Disable for Development

In `config.yaml`:
```yaml
rate_limit:
  enabled: false
```

Or adjust limits:
```yaml
rate_limit:
  enabled: true
  auth_max: 10           # 10 requests
  auth_expiration: "1m"  # per minute
  api_max: 200           # 200 requests
  api_expiration: "1m"   # per minute
```

### Viewing Audit Logs

All important actions are logged to the audit log. To view them:

```bash
# Via API (requires authentication)
curl -H "Authorization: Bearer <token>" \
  http://localhost:8080/api/v1/audit

# Filter by entity type
curl -H "Authorization: Bearer <token>" \
  "http://localhost:8080/api/v1/audit?entity_type=source_connection"

# Filter by action
curl -H "Authorization: Bearer <token>" \
  "http://localhost:8080/api/v1/audit?action=create"
```

Audit logs track:
- User login/logout
- Source/target connection changes
- Table mapping changes
- CDC job operations

## Still Having Issues?

1. Check API server logs for errors
2. Check browser console (F12) for network errors
3. Check connector logs for database connection errors
4. Verify all services are running:
   - PostgreSQL (port 5432)
   - API Server (port 8080)
   - Frontend Dev Server (port 5173)
   - **JT400 Connector (port 8082)** - Required for AS/400 connections

4. Review logs:
   ```bash
   # API logs (if running in terminal)
   # Check terminal where you ran `make run-api`

   # Docker logs
   docker compose logs postgres
   docker compose logs api
   ```

## UI / Mappings Page Issues

### CDC Quick Action Dropdown Not Visible

**Symptom:** The CDC dropdown menu is cut off or hidden behind other elements.

**Solution:** This was fixed by using portal-based fixed positioning. The dropdown now renders outside the table hierarchy with `position: fixed` and automatically positions above the button if there's insufficient space below.

If you see this issue, ensure you have the latest frontend code:
```bash
docker compose build web
docker compose up -d web
# Then hard refresh browser (Cmd+Shift+R or Ctrl+Shift+R)
```

### Batch Load Error: "name must contain only alphanumeric characters..."

**Symptom:** Batch Load fails with validation error about name characters.

**Cause:** Job names cannot contain parentheses `()`. The batch load was using `Batch Load (X tables)`.

**Solution:** Fixed by changing the name format to `Batch Load - X tables` (using hyphen instead of parentheses).

### Batch CDC Not Showing Options

**Symptom:** Clicking Batch CDC runs immediately without showing snapshot mode options.

**Solution:** Added a dropdown menu to Batch CDC with three options:
- **CDC Only** - Sync changes only (snapshot: never)
- **Load All + CDC** - Full snapshot then sync (snapshot: initial)
- **Smart Sync** - Load if needed, then sync (snapshot: when_needed)

### CDC Job Creation Returns 500 Error

**Symptom:** Creating a CDC job from quick action returns HTTP 500 with foreign key constraint error.

**Cause:** Frontend sending `table_mapping_ids` (plural/array) but API expects `table_mapping_id` (singular/string).

**Solution:** Ensure frontend uses `table_mapping_id` (singular) for the API request. If you see this error, rebuild and restart the web container to get the latest code.

## CDC / Kafka Connect Issues

### JDBC Sink Connector Fails with "Unknown field: id"

**Symptom:** CDC job starts but sink connector task fails with error:
```
java.lang.IllegalArgumentException: Unknown field: id
at org.apache.kafka.connect.transforms.ExtractField.apply
```

**Cause:** The `ExtractField$Key` transformation was configured with target column names (lowercase, e.g., `id`) but Kafka record keys from Debezium use source column names (AS/400 uppercase, e.g., `ID`).

**Solution:** Fixed in the codebase. The JDBC sink connector now uses source column names for the `extractKey` transform. If you see this error, rebuild and restart the API:
```bash
docker compose build api
docker compose up -d api
```

### JDBC Sink Connector Fails with "record value schema does not contain field"

**Symptom:** CDC job starts but sink connector task fails with error:
```
PK mode for table 'xxx' is RECORD_VALUE with configured PK fields [id],
but record value schema does not contain field: id
```

**Cause:** The `pk.fields` configuration was using target column names (lowercase) but Debezium record values contain source column names (AS/400 uppercase).

**Solution:** Fixed in the codebase. Both `pk.fields` and `extractKey.field` now use source column names from the column mappings. The connector correctly maps:
- `pk.fields`: Source column name (e.g., `ID`) - for JDBC sink upsert
- `extractKey.field`: Source column name (e.g., `ID`) - for key extraction

To verify the fix is applied, check the sink connector config:
```bash
curl -s http://localhost:8083/connectors/<sink-connector-name>/config | jq '{pk_fields: .["pk.fields"], extractKey_field: .["transforms.extractKey.field"]}'
```

Both should show the AS/400 column name (uppercase).

### CDC Job Shows "Running" but No Data in Target

**Symptom:** CDC job status shows "running" but target table is empty or has no new data.

**Diagnosis Steps:**

1. **Check connector status:**
   ```bash
   curl -s http://localhost:8083/connectors/<connector-name>/status | jq '.'
   ```
   Look for `tasks[0].state` - should be "RUNNING", not "FAILED".

2. **Check Kafka Connect logs for errors:**
   ```bash
   docker compose logs kafka-connect --tail=100 | grep -iE "error|exception"
   ```

3. **Verify Kafka topic has data:**
   ```bash
   docker compose exec kafka kafka-console-consumer \
     --bootstrap-server localhost:9092 \
     --topic datasync.<LIBRARY>.<TABLE> \
     --from-beginning --max-messages 5 --timeout-ms 5000
   ```

4. **Check target database:**
   ```bash
   docker compose exec postgres psql -U datasync -d <target_db> \
     -c "SELECT COUNT(*) FROM <target_table>;"
   ```

### CDC Snapshot Completed but Streaming Not Working

**Symptom:** Initial snapshot data appears in target but real-time changes are not replicated.

**Cause:** Journal configuration may be incorrect or AS/400 journaling is not enabled for the table.

**Solution:**
1. Verify journal name and library are correct in CDC job configuration
2. Ensure the AS/400 table has journaling enabled
3. Check that the journal receiver is accessible by the connection user

### Kafka Connect Worker Timeout on Delete

**Symptom:** Deleting connectors returns timeout error:
```
Request timed out. The worker is currently ensuring membership in the cluster
```

**Solution:** Restart Kafka Connect:
```bash
docker compose restart kafka-connect
sleep 30
curl -s http://localhost:8083/connectors
```

If the issue persists, restart the entire Kafka stack:
```bash
docker compose --profile kafka down
docker compose --profile kafka up -d
```
