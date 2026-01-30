#!/bin/bash
# DataSync Production Backup Script
# This script backs up the PostgreSQL database and Docker volumes

set -euo pipefail

# Configuration
BACKUP_DIR="${BACKUP_DIR:-./backups}"
VOLUME_BACKUP_DIR="${VOLUME_BACKUP_DIR:-./volume-backups}"
RETENTION_DAYS="${RETENTION_DAYS:-7}"
COMPOSE_FILE="${COMPOSE_FILE:-docker-compose.prod.yml}"
TIMESTAMP=$(date +%Y%m%d-%H%M%S)

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Logging functions
log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if Docker Compose is available
check_requirements() {
    if ! command -v docker &> /dev/null; then
        log_error "Docker is not installed or not in PATH"
        exit 1
    fi

    if ! docker compose version &> /dev/null; then
        log_error "Docker Compose is not installed or not in PATH"
        exit 1
    fi
}

# Create backup directories
create_backup_dirs() {
    mkdir -p "$BACKUP_DIR"
    mkdir -p "$VOLUME_BACKUP_DIR"
}

# Backup PostgreSQL database
backup_database() {
    log_info "Starting database backup..."

    local backup_file="$BACKUP_DIR/datasync-db-$TIMESTAMP.sql.gz"

    if docker compose -f "$COMPOSE_FILE" exec -T postgres pg_dump -U datasync datasync | gzip > "$backup_file"; then
        local size=$(du -h "$backup_file" | cut -f1)
        log_info "Database backup completed: $backup_file ($size)"

        # Verify backup
        if gzip -t "$backup_file" 2>/dev/null; then
            log_info "Database backup verified successfully"
        else
            log_error "Database backup verification failed"
            return 1
        fi
    else
        log_error "Database backup failed"
        return 1
    fi
}

# Backup Docker volumes
backup_volumes() {
    log_info "Starting volume backups..."

    local volume_dir="$VOLUME_BACKUP_DIR/$TIMESTAMP"
    mkdir -p "$volume_dir"

    # List of volumes to backup
    local volumes=(
        "postgres-data"
        "kafka-data"
        "grafana-data"
        "prometheus-data"
        "victoriametrics-data"
    )

    for volume in "${volumes[@]}"; do
        log_info "Backing up volume: $volume"

        local volume_backup="$volume_dir/${volume}.tar.gz"

        if docker run --rm \
            -v "datasync_${volume}:/data:ro" \
            -v "$volume_dir:/backup" \
            alpine tar czf "/backup/${volume}.tar.gz" -C /data . 2>/dev/null; then

            local size=$(du -h "$volume_backup" | cut -f1)
            log_info "Volume backup completed: $volume ($size)"
        else
            log_warn "Volume backup failed: $volume (volume might not exist)"
        fi
    done

    log_info "All volume backups completed in: $volume_dir"
}

# Cleanup old backups
cleanup_old_backups() {
    log_info "Cleaning up backups older than $RETENTION_DAYS days..."

    # Cleanup database backups
    local db_deleted=$(find "$BACKUP_DIR" -name "datasync-db-*.sql.gz" -type f -mtime +$RETENTION_DAYS -delete -print | wc -l)
    if [ "$db_deleted" -gt 0 ]; then
        log_info "Deleted $db_deleted old database backup(s)"
    fi

    # Cleanup volume backups
    local vol_deleted=$(find "$VOLUME_BACKUP_DIR" -type d -mtime +$RETENTION_DAYS -exec rm -rf {} + 2>/dev/null | wc -l)
    if [ "$vol_deleted" -gt 0 ]; then
        log_info "Deleted $vol_deleted old volume backup(s)"
    fi
}

# Encrypt backup (optional)
encrypt_backup() {
    local file=$1
    local encrypted_file="${file}.gpg"

    if [ -z "${BACKUP_ENCRYPTION_PASSWORD:-}" ]; then
        log_warn "BACKUP_ENCRYPTION_PASSWORD not set, skipping encryption"
        return 0
    fi

    log_info "Encrypting backup: $file"

    if echo "$BACKUP_ENCRYPTION_PASSWORD" | gpg --batch --yes --passphrase-fd 0 --symmetric --cipher-algo AES256 -o "$encrypted_file" "$file"; then
        log_info "Backup encrypted: $encrypted_file"
        rm "$file"  # Remove unencrypted backup
    else
        log_error "Backup encryption failed"
        return 1
    fi
}

# Upload to S3 (optional)
upload_to_s3() {
    if [ -z "${S3_BUCKET:-}" ]; then
        return 0
    fi

    log_info "Uploading backups to S3: $S3_BUCKET"

    if command -v aws &> /dev/null; then
        aws s3 sync "$BACKUP_DIR" "s3://$S3_BUCKET/database/" --exclude "*" --include "datasync-db-$TIMESTAMP.*"
        aws s3 sync "$VOLUME_BACKUP_DIR/$TIMESTAMP" "s3://$S3_BUCKET/volumes/$TIMESTAMP/"
        log_info "Backups uploaded to S3"
    else
        log_warn "AWS CLI not installed, skipping S3 upload"
    fi
}

# Send notification (optional)
send_notification() {
    local status=$1
    local message=$2

    if [ -z "${SLACK_WEBHOOK_URL:-}" ]; then
        return 0
    fi

    local color="good"
    if [ "$status" != "success" ]; then
        color="danger"
    fi

    local payload=$(cat <<EOF
{
    "attachments": [{
        "color": "$color",
        "title": "DataSync Backup $status",
        "text": "$message",
        "footer": "DataSync Backup",
        "ts": $(date +%s)
    }]
}
EOF
)

    curl -X POST -H 'Content-type: application/json' \
        --data "$payload" \
        "$SLACK_WEBHOOK_URL" &>/dev/null || true
}

# Display backup summary
show_summary() {
    log_info "Backup Summary"
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo "Database Backups:"
    ls -lh "$BACKUP_DIR" | grep "datasync-db-$TIMESTAMP" || echo "  None"
    echo ""
    echo "Volume Backups:"
    du -sh "$VOLUME_BACKUP_DIR/$TIMESTAMP" 2>/dev/null || echo "  None"
    echo ""
    echo "Total Backup Size:"
    du -sh "$BACKUP_DIR" "$VOLUME_BACKUP_DIR" 2>/dev/null || echo "  Unknown"
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
}

# Main backup function
main() {
    log_info "DataSync Backup Started - $TIMESTAMP"

    check_requirements
    create_backup_dirs

    local exit_code=0

    # Database backup
    if ! backup_database; then
        exit_code=1
    fi

    # Volume backups (optional)
    if [ "${BACKUP_VOLUMES:-yes}" = "yes" ]; then
        if ! backup_volumes; then
            exit_code=1
        fi
    fi

    # Cleanup old backups
    cleanup_old_backups

    # Optional: Encrypt backups
    if [ -n "${BACKUP_ENCRYPTION_PASSWORD:-}" ]; then
        for file in "$BACKUP_DIR"/datasync-db-$TIMESTAMP.sql.gz; do
            if [ -f "$file" ]; then
                encrypt_backup "$file"
            fi
        done
    fi

    # Optional: Upload to S3
    upload_to_s3

    # Show summary
    show_summary

    # Send notification
    if [ $exit_code -eq 0 ]; then
        send_notification "success" "All backups completed successfully"
        log_info "Backup completed successfully"
    else
        send_notification "failed" "Some backups failed, please check logs"
        log_error "Backup completed with errors"
    fi

    exit $exit_code
}

# Run main function
main "$@"
