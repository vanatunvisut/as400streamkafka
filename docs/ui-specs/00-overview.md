# 400Stream UI Specifications

## Overview

This folder contains UI specifications for each page/feature in the 400Stream application - an AS/400 to Kafka replication platform.

## Pages

| Page | Path | Status |
|------|------|--------|
| Login | `/login` | ✅ Implemented |
| Dashboard | `/` | ✅ Implemented |
| Connections | `/connections` | ✅ Implemented |
| Streams | `/streams` | ✅ Implemented |
| CDC Jobs | `/cdc-jobs` | ✅ Implemented |
| Initial Load | `/initial-load` | ✅ Implemented |
| Monitoring | `/monitoring` | ✅ Implemented |
| Settings | `/settings` | ✅ Implemented |
| Alerts | `/alerts` | ✅ Implemented |

## Architecture

400Stream streams data from AS/400 systems to Kafka topics using:
- **Kafka Connect** with **Debezium IBM i Connector** for CDC
- **JT400 Connector** for metadata and initial load operations

## Entity Relationships

```
┌─────────────────────┐
│  SourceConnection   │  AS/400 host, library, credentials
│    (AS/400)         │
└─────────┬───────────┘
          │
          │ has many
          ▼
    ┌─────────────────────┐
    │       Stream        │  Source table → Kafka topic mapping
    └─────────┬───────────┘
              │
              │ references (1:N)
              │
     ┌────────┴────────┐
     ▼                 ▼
┌──────────────┐  ┌──────────────┐
│ InitialLoad  │  │   CDCJob     │
│    Job       │  │              │
└──────────────┘  └──────────────┘
        │                 │
        └────────┬────────┘
                 ▼
          ┌─────────────┐
          │    Kafka    │  End destination (topics)
          └─────────────┘
```

### Key Relationships

| Entity | Relationship | Description |
|--------|--------------|-------------|
| Stream | belongs to | 1 SourceConnection |
| Stream | maps to | 1 Kafka topic |
| InitialLoadJob | references | Stream(s) for bulk snapshot |
| CDCJob | references | Stream(s) for real-time sync |

## User Flow (Step by Step)

| Step | Page | Action | Purpose |
|------|------|--------|---------|
| 1 | Login | Authenticate | Access the system |
| 2 | Dashboard | View overview | See system status, start setup wizard |
| 3 | Connections | Create Source | Connect to AS/400 (host, library, credentials) |
| 4 | Streams | Create Stream | Map source table → Kafka topic |
| 5 | Initial Load | Run Job (optional) | Bulk snapshot of existing data to Kafka |
| 6 | CDC Jobs | Start Job | Capture real-time changes to Kafka |
| 7 | Monitoring | Monitor | View throughput, latency, alerts |

### Flow Diagram

```
                         ┌──────────────────────────────────────────┐
                         │           SETUP PHASE                    │
                         ├──────────────────────────────────────────┤
Step 1: Connection       │  AS/400 ←───── SourceConnection          │
                         └──────────────────────────────────────────┘
                                            │
                                            ▼
                         ┌──────────────────────────────────────────┐
                         │          STREAM PHASE                    │
                         ├──────────────────────────────────────────┤
Step 2: Stream           │  LIBRARY.TABLE → Kafka topic             │
                         └──────────────────────────────────────────┘
                                            │
                         ┌──────────────────┴──────────────────┐
                         ▼                                     ▼
          ┌──────────────────────────┐       ┌──────────────────────────┐
          │      INITIAL LOAD        │       │        CDC JOB           │
          │   (One-time snapshot)    │       │ (Continuous replication) │
          ├──────────────────────────┤       ├──────────────────────────┤
Step 3:   │ • Snapshot existing rows │ Step 4│ • Read AS/400 journals   │
          │ • Batch to Kafka         │       │ • Stream changes to Kafka│
          │ • Progress tracking      │       │ • Real-time sync         │
          └──────────────────────────┘       └──────────────────────────┘
                         │                                     │
                         └──────────────┬──────────────────────┘
                                        ▼
                         ┌──────────────────────────────────────────┐
                         │           MONITORING                     │
                         ├──────────────────────────────────────────┤
Step 5:                  │  • Throughput (rows/sec)                 │
                         │  • Latency (replication lag)             │
                         │  • Alerts for errors or lag              │
                         └──────────────────────────────────────────┘
```

### Typical Usage Scenarios

| Scenario | Steps | Description |
|----------|-------|-------------|
| **Full Stream Setup** | Initial Load → CDC | Snapshot history first, then sync changes |
| **New Data Only** | CDC Only (snapshot: never) | Only capture changes going forward |
| **One-time Snapshot** | Initial Load Only | Point-in-time data export to Kafka |

## Design System

### Colors (Dark Theme)
- Background: `hsl(240, 10%, 3.9%)` (#09090b)
- Card: `hsl(240, 10%, 3.9%)` (#09090b)
- Primary: `hsl(0, 0%, 98%)` (#fafafa)
- Muted: `hsl(240, 3.7%, 15.9%)` (#27272a)
- Border: `hsl(240, 3.7%, 15.9%)` (#27272a)

### Typography
- Font: System fonts (sans-serif)
- Headings: Bold, 2xl for page titles
- Body: Regular, sm-base

### Components
- Buttons: Rounded-md, primary/secondary variants
- Inputs: Rounded-md with border
- Cards: Rounded-lg with border
- Tables: Full width with hover states

## API Base URL

All API calls use `/api/v1` prefix.

## Authentication

JWT token stored in `localStorage` as `access_token`.
