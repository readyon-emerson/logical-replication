# PostgreSQL Bidirectional Logical Replication

```
┌──────────────────┐                    ┌──────────────────┐
│     Legacy       │                    │     Harmony      │
│   (port 5432)    │                    │   (port 5433)    │
│                  │                    │                  │
│  ┌────────────┐  │  pub_to_harmony    │  ┌────────────┐  │
│  │ pub_to_    │──┼───────────────────▶│  │ sub_from_  │  │
│  │ harmony    │  │ (copies existing)  │  │ legacy     │  │
│  └────────────┘  │                    │  └────────────┘  │
│                  │                    │                  │
│  ┌────────────┐  │  pub_to_legacy     │  ┌────────────┐  │
│  │ sub_from_  │◀─┼────────────────────┼──│ pub_to_    │  │
│  │ harmony    │  │   (no copy)        │  │ legacy     │  │
│  └────────────┘  │                    │  └────────────┘  │
└──────────────────┘                    └──────────────────┘
```

Existing data copies from legacy → harmony on setup. Both directions use `origin = none` to prevent loops.

## Quick Start

```bash
make setup
```

Opens http://localhost:8080 with web UI.

## Commands

| Command | Description |
|---------|-------------|
| `make setup` | Full setup + start web |
| `make up` | Start databases |
| `make down` | Stop databases |
| `make clean` | Stop + remove volumes |
| `make migrate` | Create tables |
| `make replication` | Setup pub/sub |
| `make web` | Start web UI |

## Requirements

Docker, Go 1.24+, jq, psql
