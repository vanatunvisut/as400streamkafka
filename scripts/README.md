# 400Stream Backup and Restore Scripts

This directory contains production-ready backup and restore scripts for 400Stream.

## Scripts

### backup.sh

Automated backup script that creates backups of:
- PostgreSQL database
- Docker volumes (optional)

Features:
- Automatic cleanup of old backups
- Optional encryption with GPG
- Optional upload to S3
- Slack notifications
- Backup verification

**Usage:**

```bash
# Basic backup (database only)
./scripts/backup.sh

# Backup with volumes
BACKUP_VOLUMES=yes ./scripts/backup.sh

# Backup with encryption
BACKUP_ENCRYPTION_PASSWORD="your-password" ./scripts/backup.sh

# Backup with S3 upload
S3_BUCKET="my-backup-bucket" ./scripts/backup.sh

# Custom retention (default: 7 days)
RETENTION_DAYS=30 ./scripts/backup.sh

# All options combined
BACKUP_VOLUMES=yes \
BACKUP_ENCRYPTION_PASSWORD="your-password" \
S3_BUCKET="my-backup-bucket" \
RETENTION_DAYS=30 \
SLACK_WEBHOOK_URL="https://hooks.slack.com/..." \
./scripts/backup.sh
```

**Environment Variables:**

- `BACKUP_DIR`: Backup directory (default: `./backups`)
- `VOLUME_BACKUP_DIR`: Volume backup directory (default: `./volume-backups`)
- `RETENTION_DAYS`: Number of days to keep backups (default: `7`)
- `BACKUP_VOLUMES`: Backup volumes (default: `yes`)
- `BACKUP_ENCRYPTION_PASSWORD`: Password for GPG encryption (optional)
- `S3_BUCKET`: S3 bucket for backup upload (optional)
- `SLACK_WEBHOOK_URL`: Slack webhook for notifications (optional)
- `COMPOSE_FILE`: Docker Compose file (default: `docker-compose.prod.yml`)

**Automated Backups with Cron:**

```bash
# Edit crontab
crontab -e

# Add daily backup at 2 AM
0 2 * * * cd /path/to/datasync && BACKUP_VOLUMES=yes RETENTION_DAYS=7 ./scripts/backup.sh >> /var/log/datasync-backup.log 2>&1

# Add weekly full backup with encryption on Sundays at 3 AM
0 3 * * 0 cd /path/to/datasync && BACKUP_VOLUMES=yes BACKUP_ENCRYPTION_PASSWORD="your-password" RETENTION_DAYS=30 ./scripts/backup.sh >> /var/log/datasync-backup.log 2>&1
```

### restore.sh

Interactive restore script that can restore:
- PostgreSQL database
- Docker volumes
- Both database and volumes

Features:
- Interactive menu
- Pre-restore backup creation
- Automatic decryption of encrypted backups
- Service management (stop/start)
- Rollback on failure

**Usage:**

```bash
# Interactive mode (recommended)
./scripts/restore.sh

# Command-line mode (restore specific database backup)
./scripts/restore.sh ./backups/datasync-db-20260125-020000.sql.gz

# With decryption
BACKUP_ENCRYPTION_PASSWORD="your-password" ./scripts/restore.sh ./backups/datasync-db-20260125-020000.sql.gz.gpg
```

**Interactive Menu:**

```
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  400Stream Restore Tool
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

What would you like to restore?
  1) Database only
  2) Volumes only
  3) Both database and volumes
  4) Exit

Enter your choice [1-4]:
```

**Environment Variables:**

- `BACKUP_DIR`: Backup directory (default: `./backups`)
- `VOLUME_BACKUP_DIR`: Volume backup directory (default: `./volume-backups`)
- `BACKUP_ENCRYPTION_PASSWORD`: Password for GPG decryption (if encrypted)
- `COMPOSE_FILE`: Docker Compose file (default: `docker-compose.prod.yml`)

## Backup Strategy

### Recommended Backup Schedule

**Daily Backups:**
```bash
# Database only (fast, small)
0 2 * * * cd /path/to/datasync && ./scripts/backup.sh
```

**Weekly Full Backups:**
```bash
# Database + volumes (slower, comprehensive)
0 3 * * 0 cd /path/to/datasync && BACKUP_VOLUMES=yes RETENTION_DAYS=30 ./scripts/backup.sh
```

**Monthly Archives:**
```bash
# Encrypted backup to S3
0 4 1 * * cd /path/to/datasync && BACKUP_VOLUMES=yes BACKUP_ENCRYPTION_PASSWORD="$PASSWORD" S3_BUCKET="my-bucket" RETENTION_DAYS=365 ./scripts/backup.sh
```

### Backup Types

1. **Database Backup**
   - Fast (usually < 1 minute)
   - Small size (~10-100 MB)
   - Critical data (connections, jobs, configurations)
   - Daily recommended

2. **Volume Backup**
   - Slower (5-30 minutes depending on size)
   - Large size (~1-10 GB)
   - Kafka data, metrics, Grafana dashboards
   - Weekly recommended

3. **Full Backup**
   - Both database and volumes
   - Most comprehensive
   - Weekly or monthly recommended

### Retention Policy

**Recommended retention periods:**

- **Daily backups**: 7 days
- **Weekly backups**: 30 days
- **Monthly backups**: 365 days

**Example:**
```bash
# Daily (7 days)
RETENTION_DAYS=7 ./scripts/backup.sh

# Weekly (30 days)
RETENTION_DAYS=30 BACKUP_VOLUMES=yes ./scripts/backup.sh

# Monthly (1 year)
RETENTION_DAYS=365 BACKUP_VOLUMES=yes BACKUP_ENCRYPTION_PASSWORD="..." ./scripts/backup.sh
```

## Disaster Recovery

### Scenario 1: Database Corruption

```bash
# 1. Stop services
docker compose -f docker-compose.prod.yml stop api cdc connector web

# 2. Restore database
./scripts/restore.sh

# 3. Select option 1 (Database only)
# 4. Choose the most recent backup

# 5. Verify restoration
docker compose -f docker-compose.prod.yml exec postgres psql -U datasync -d datasync -c "SELECT COUNT(*) FROM users;"

# 6. Start services
docker compose -f docker-compose.prod.yml up -d
```

### Scenario 2: Complete Data Loss

```bash
# 1. Stop all services
docker compose -f docker-compose.prod.yml down

# 2. Restore everything
./scripts/restore.sh

# 3. Select option 3 (Both database and volumes)
# 4. Choose the most recent backups

# 5. Verify all services
docker compose -f docker-compose.prod.yml ps
```

### Scenario 3: Migration to New Server

```bash
# On old server
# 1. Create full backup
BACKUP_VOLUMES=yes ./scripts/backup.sh

# 2. Copy backups to new server
rsync -avz ./backups/ ./volume-backups/ newserver:/path/to/datasync/

# On new server
# 3. Clone repository
git clone https://github.com/yourusername/datasync.git
cd datasync

# 4. Copy environment configuration
# (from old server or regenerate)

# 5. Restore backups
./scripts/restore.sh
# Choose option 3 (Both)

# 6. Verify and start
docker compose -f docker-compose.prod.yml up -d
```

## Testing Backups

**It's critical to test backups regularly!**

```bash
# 1. Create a test backup
./scripts/backup.sh

# 2. Verify backup integrity
gzip -t ./backups/datasync-db-*.sql.gz

# 3. Test restore on a test environment
# (Never test on production!)
COMPOSE_FILE=docker-compose.test.yml ./scripts/restore.sh

# 4. Verify data integrity
docker compose -f docker-compose.test.yml exec postgres psql -U datasync -d datasync -c "SELECT COUNT(*) FROM table_mappings;"
```

**Automated Backup Testing:**

```bash
#!/bin/bash
# test-backup.sh

# Create backup
./scripts/backup.sh

# Get latest backup
LATEST_BACKUP=$(ls -1t ./backups/datasync-db-*.sql.gz | head -1)

# Verify backup
if gzip -t "$LATEST_BACKUP"; then
    echo "✅ Backup integrity verified"
else
    echo "❌ Backup corrupted!"
    exit 1
fi

# Test restore (in test environment)
COMPOSE_FILE=docker-compose.test.yml ./scripts/restore.sh "$LATEST_BACKUP"

# Verify data
COUNT=$(docker compose -f docker-compose.test.yml exec -T postgres psql -U datasync -d datasync -t -c "SELECT COUNT(*) FROM users;")

if [ "$COUNT" -gt 0 ]; then
    echo "✅ Restore successful, found $COUNT users"
else
    echo "❌ Restore failed or no data"
    exit 1
fi
```

## Troubleshooting

### Backup Issues

**Issue: Backup fails with "database does not exist"**
```bash
# Check if PostgreSQL is running
docker compose -f docker-compose.prod.yml ps postgres

# Check PostgreSQL logs
docker compose -f docker-compose.prod.yml logs postgres
```

**Issue: Volume backup fails**
```bash
# Check if volumes exist
docker volume ls | grep datasync

# Check volume permissions
docker run --rm -v datasync_postgres-data:/data alpine ls -la /data
```

**Issue: Backup too large**
```bash
# Check database size
docker compose -f docker-compose.prod.yml exec postgres psql -U datasync -d datasync -c "SELECT pg_size_pretty(pg_database_size('datasync'));"

# Check table sizes
docker compose -f docker-compose.prod.yml exec postgres psql -U datasync -d datasync -c "SELECT schemaname, tablename, pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) FROM pg_tables ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC LIMIT 10;"
```

### Restore Issues

**Issue: Restore fails with "connection refused"**
```bash
# Ensure PostgreSQL is running
docker compose -f docker-compose.prod.yml up -d postgres

# Wait for PostgreSQL to be ready
sleep 10
```

**Issue: Restore fails with "permission denied"**
```bash
# Check file permissions
ls -l ./backups/

# Make backups readable
chmod 644 ./backups/*.sql.gz
```

**Issue: Services won't start after restore**
```bash
# Check PostgreSQL logs
docker compose -f docker-compose.prod.yml logs postgres

# Check if database was created
docker compose -f docker-compose.prod.yml exec postgres psql -U datasync -l

# Verify database content
docker compose -f docker-compose.prod.yml exec postgres psql -U datasync -d datasync -c "\dt"
```

## Security Considerations

### Backup Encryption

**Always encrypt backups in production:**

```bash
# Generate strong encryption password
BACKUP_ENCRYPTION_PASSWORD=$(openssl rand -base64 32)

# Save password securely (e.g., password manager, vault)

# Create encrypted backup
BACKUP_ENCRYPTION_PASSWORD="your-password" ./scripts/backup.sh
```

### Secure Storage

**Store backups securely:**

1. **Use encrypted volumes**
2. **Restrict file permissions:**
   ```bash
   chmod 700 ./backups
   chmod 600 ./backups/*
   ```
3. **Use S3 with encryption:**
   ```bash
   aws s3api put-bucket-encryption \
       --bucket my-backup-bucket \
       --server-side-encryption-configuration '{
           "Rules": [{
               "ApplyServerSideEncryptionByDefault": {
                   "SSEAlgorithm": "AES256"
               }
           }]
       }'
   ```

### Access Control

**Restrict backup access:**

```bash
# Create backup user
sudo useradd -r -s /bin/bash backup-user

# Set ownership
sudo chown -R backup-user:backup-user ./backups ./volume-backups

# Restrict permissions
sudo chmod 700 ./backups ./volume-backups
```

## Monitoring

### Backup Monitoring

**Monitor backup success:**

```bash
# Check last backup age
find ./backups -name "datasync-db-*.sql.gz" -type f -mtime -1

# Alert if no backup in last 24 hours
if [ -z "$(find ./backups -name 'datasync-db-*.sql.gz' -type f -mtime -1)" ]; then
    echo "⚠️ No backup in last 24 hours!"
fi
```

**Prometheus metrics (custom exporter):**

```prometheus
# backup_last_success_timestamp
# backup_size_bytes
# backup_duration_seconds
```

## Support

For issues or questions:
- GitHub Issues: https://github.com/yourusername/datasync/issues
- Documentation: See DOCKER_PRODUCTION.md
- Email: support@yourdomain.com
