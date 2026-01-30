#!/bin/bash
# DataSync Production Restore Script
# This script restores the PostgreSQL database and Docker volumes from backups

set -euo pipefail

# Configuration
BACKUP_DIR="${BACKUP_DIR:-./backups}"
VOLUME_BACKUP_DIR="${VOLUME_BACKUP_DIR:-./volume-backups}"
COMPOSE_FILE="${COMPOSE_FILE:-docker-compose.prod.yml}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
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

log_prompt() {
    echo -e "${BLUE}[PROMPT]${NC} $1"
}

# Check requirements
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

# List available backups
list_database_backups() {
    log_info "Available database backups:"
    echo ""

    if [ -d "$BACKUP_DIR" ]; then
        local backups=$(ls -1t "$BACKUP_DIR"/datasync-db-*.sql.gz 2>/dev/null || true)

        if [ -z "$backups" ]; then
            log_warn "No database backups found in $BACKUP_DIR"
            return 1
        fi

        local i=1
        while IFS= read -r backup; do
            local size=$(du -h "$backup" | cut -f1)
            local date=$(basename "$backup" | sed 's/datasync-db-\(.*\)\.sql\.gz/\1/')
            echo "  [$i] $date ($size)"
            i=$((i + 1))
        done <<< "$backups"

        echo ""
    else
        log_error "Backup directory not found: $BACKUP_DIR"
        return 1
    fi
}

# List available volume backups
list_volume_backups() {
    log_info "Available volume backups:"
    echo ""

    if [ -d "$VOLUME_BACKUP_DIR" ]; then
        local backups=$(ls -1dt "$VOLUME_BACKUP_DIR"/*/ 2>/dev/null | head -10 || true)

        if [ -z "$backups" ]; then
            log_warn "No volume backups found in $VOLUME_BACKUP_DIR"
            return 1
        fi

        local i=1
        while IFS= read -r backup; do
            local date=$(basename "$backup")
            local size=$(du -sh "$backup" 2>/dev/null | cut -f1)
            echo "  [$i] $date ($size)"
            i=$((i + 1))
        done <<< "$backups"

        echo ""
    else
        log_error "Volume backup directory not found: $VOLUME_BACKUP_DIR"
        return 1
    fi
}

# Decrypt backup if encrypted
decrypt_backup() {
    local file=$1

    if [ ! -f "$file" ] && [ -f "${file}.gpg" ]; then
        log_info "Encrypted backup found, decrypting..."

        if [ -z "${BACKUP_ENCRYPTION_PASSWORD:-}" ]; then
            log_error "BACKUP_ENCRYPTION_PASSWORD not set, cannot decrypt"
            return 1
        fi

        if echo "$BACKUP_ENCRYPTION_PASSWORD" | gpg --batch --yes --passphrase-fd 0 --decrypt -o "$file" "${file}.gpg"; then
            log_info "Backup decrypted successfully"
        else
            log_error "Backup decryption failed"
            return 1
        fi
    fi

    if [ ! -f "$file" ]; then
        log_error "Backup file not found: $file"
        return 1
    fi
}

# Restore database
restore_database() {
    local backup_file=$1

    log_warn "This will REPLACE the current database with the backup!"
    log_prompt "Are you sure you want to continue? (yes/no)"
    read -r confirmation

    if [ "$confirmation" != "yes" ]; then
        log_info "Database restore cancelled"
        return 1
    fi

    log_info "Creating pre-restore backup..."
    local pre_restore_backup="$BACKUP_DIR/pre-restore-$(date +%Y%m%d-%H%M%S).sql.gz"
    if docker compose -f "$COMPOSE_FILE" exec -T postgres pg_dump -U datasync datasync 2>/dev/null | gzip > "$pre_restore_backup"; then
        log_info "Pre-restore backup created: $pre_restore_backup"
    else
        log_warn "Pre-restore backup failed, continuing anyway..."
    fi

    log_info "Stopping services that depend on database..."
    docker compose -f "$COMPOSE_FILE" stop api cdc connector web 2>/dev/null || true

    log_info "Restoring database from: $backup_file"

    # Drop existing connections
    docker compose -f "$COMPOSE_FILE" exec -T postgres psql -U datasync -d postgres -c \
        "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = 'datasync' AND pid <> pg_backend_pid();" \
        2>/dev/null || true

    # Drop and recreate database
    docker compose -f "$COMPOSE_FILE" exec -T postgres psql -U datasync -d postgres -c \
        "DROP DATABASE IF EXISTS datasync;" 2>/dev/null || true

    docker compose -f "$COMPOSE_FILE" exec -T postgres psql -U datasync -d postgres -c \
        "CREATE DATABASE datasync;" 2>/dev/null || true

    # Restore from backup
    if gunzip -c "$backup_file" | docker compose -f "$COMPOSE_FILE" exec -T postgres psql -U datasync -d datasync; then
        log_info "Database restored successfully"

        log_info "Starting services..."
        docker compose -f "$COMPOSE_FILE" up -d

        log_info "Waiting for services to be healthy..."
        sleep 10

        log_info "Database restore completed successfully"
        return 0
    else
        log_error "Database restore failed"

        log_warn "Attempting to restore from pre-restore backup..."
        if [ -f "$pre_restore_backup" ]; then
            gunzip -c "$pre_restore_backup" | docker compose -f "$COMPOSE_FILE" exec -T postgres psql -U datasync -d datasync
            log_info "Restored from pre-restore backup"
        fi

        return 1
    fi
}

# Restore volumes
restore_volumes() {
    local backup_dir=$1

    if [ ! -d "$backup_dir" ]; then
        log_error "Volume backup directory not found: $backup_dir"
        return 1
    fi

    log_warn "This will REPLACE the current volumes with the backup!"
    log_prompt "Are you sure you want to continue? (yes/no)"
    read -r confirmation

    if [ "$confirmation" != "yes" ]; then
        log_info "Volume restore cancelled"
        return 1
    fi

    log_info "Stopping all services..."
    docker compose -f "$COMPOSE_FILE" down

    local volumes=$(ls "$backup_dir"/*.tar.gz 2>/dev/null || true)

    if [ -z "$volumes" ]; then
        log_warn "No volume backups found in $backup_dir"
        return 1
    fi

    for volume_backup in $volumes; do
        local volume_name=$(basename "$volume_backup" .tar.gz)
        log_info "Restoring volume: $volume_name"

        # Remove existing volume
        docker volume rm "datasync_${volume_name}" 2>/dev/null || true

        # Create new volume
        docker volume create "datasync_${volume_name}"

        # Restore volume data
        if docker run --rm \
            -v "datasync_${volume_name}:/data" \
            -v "$backup_dir:/backup:ro" \
            alpine sh -c "cd /data && tar xzf /backup/${volume_name}.tar.gz"; then
            log_info "Volume restored: $volume_name"
        else
            log_error "Volume restore failed: $volume_name"
        fi
    done

    log_info "Starting services..."
    docker compose -f "$COMPOSE_FILE" up -d

    log_info "Volume restore completed"
}

# Interactive mode
interactive_restore() {
    echo ""
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo "  DataSync Restore Tool"
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    echo ""
    echo "What would you like to restore?"
    echo "  1) Database only"
    echo "  2) Volumes only"
    echo "  3) Both database and volumes"
    echo "  4) Exit"
    echo ""
    log_prompt "Enter your choice [1-4]:"
    read -r choice

    case $choice in
        1)
            if list_database_backups; then
                log_prompt "Enter the backup number to restore:"
                read -r backup_num

                local backup_file=$(ls -1t "$BACKUP_DIR"/datasync-db-*.sql.gz 2>/dev/null | sed -n "${backup_num}p")

                if [ -n "$backup_file" ]; then
                    decrypt_backup "$backup_file"
                    restore_database "$backup_file"
                else
                    log_error "Invalid backup number"
                fi
            fi
            ;;
        2)
            if list_volume_backups; then
                log_prompt "Enter the backup number to restore:"
                read -r backup_num

                local backup_dir=$(ls -1dt "$VOLUME_BACKUP_DIR"/*/ 2>/dev/null | sed -n "${backup_num}p")

                if [ -n "$backup_dir" ]; then
                    restore_volumes "$backup_dir"
                else
                    log_error "Invalid backup number"
                fi
            fi
            ;;
        3)
            if list_database_backups; then
                log_prompt "Enter the database backup number:"
                read -r db_backup_num

                local db_backup=$(ls -1t "$BACKUP_DIR"/datasync-db-*.sql.gz 2>/dev/null | sed -n "${db_backup_num}p")

                if [ -n "$db_backup" ]; then
                    if list_volume_backups; then
                        log_prompt "Enter the volume backup number:"
                        read -r vol_backup_num

                        local vol_backup=$(ls -1dt "$VOLUME_BACKUP_DIR"/*/ 2>/dev/null | sed -n "${vol_backup_num}p")

                        if [ -n "$vol_backup" ]; then
                            decrypt_backup "$db_backup"
                            restore_database "$db_backup" && restore_volumes "$vol_backup"
                        else
                            log_error "Invalid volume backup number"
                        fi
                    fi
                else
                    log_error "Invalid database backup number"
                fi
            fi
            ;;
        4)
            log_info "Exiting..."
            exit 0
            ;;
        *)
            log_error "Invalid choice"
            exit 1
            ;;
    esac
}

# Command-line mode
restore_from_file() {
    local backup_file=$1

    if [ ! -f "$backup_file" ]; then
        log_error "Backup file not found: $backup_file"
        exit 1
    fi

    decrypt_backup "$backup_file"
    restore_database "$backup_file"
}

# Main function
main() {
    log_info "DataSync Restore Tool"

    check_requirements

    if [ $# -eq 0 ]; then
        # Interactive mode
        interactive_restore
    else
        # Command-line mode
        restore_from_file "$1"
    fi
}

# Run main function
main "$@"
