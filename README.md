# Nest — Backend

A Go worker that collects user counts from multiple Firebase projects and stores them as timestamped snapshots. Built as the backend for an indie developer dashboard — one place to track user numbers across all your apps.

## What it does

- Reads service account credentials for multiple Firebase projects
- Counts documents in a target collection for each app (via Firestore aggregation queries)
- Runs the counts concurrently with `errgroup` (bounded parallelism)
- Aggregates the results and writes a timestamped snapshot to Nest's own Firestore
- Each run appends a new snapshot, building a history over time (for trend/graphs)

## Architecture

The project follows a layered structure with a one-way dependency flow (`main → job → firebase / provider / store / config`):

```
nest_backend/
├── cmd/nest/            # Entry point — wiring only
├── internal/
│   ├── config/          # App configuration (collection name, etc.)
│   ├── firebase/        # Firebase Admin SDK client setup
│   ├── provider/        # Data providers — counts documents in a collection
│   ├── job/             # Orchestration — reads credentials, counts, aggregates
│   ├── store/           # Writes snapshots to Nest's own Firestore
│   └── model/           # Domain models (Snapshot, AppMetric)
├── credentials/         # Service accounts of tracked apps (gitignored)
└── nest-credentials/    # Nest's own service account (gitignored)
```


## Tech stack

- **Go**
- **Firebase Admin SDK** (`firebase.google.com/go`)
- **Cloud Firestore** (`cloud.google.com/go/firestore`)
- **errgroup** (`golang.org/x/sync/errgroup`) for concurrent counting

## Setup

1. Place the service account JSON files of the apps you want to track in a `credentials/` folder.
2. Place Nest's own Firebase service account JSON in a `nest-credentials/` folder.
3. Both folders are gitignored — credentials never get committed.

Run:

```bash
go run cmd/nest/main.go
```

Each run counts the users of every tracked app and writes a snapshot to the `snapshots` collection in Nest's Firestore.

## Roadmap

- [ ] Move credentials from files to environment variables / secrets (deploy prerequisite)
- [ ] Automated scheduled runs (cron)
- [ ] Flutter dashboard to display snapshots and trends
- [ ] Flexible per-app collection names

## Status

Working single-user backend. Currently triggered manually; scheduling and the frontend are in progress.
