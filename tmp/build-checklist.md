# MPP CLI — build checklist

A working plan for the Go tool that simulates a distributed query across three **segments** (local “shards”). The **scatter-gather** pattern is the backbone: the coordinator **scatters** the same logical query to every segment in parallel; each segment answers using only its local data; the coordinator **gathers** partial answers and **aggregates** them into one global result.

---

## Scatter–gather (reference)

| Phase | What happens |
|--------|----------------|
| **Scatter** | Coordinator parses the SQL-like request once, then sends the same plan (filter + aggregation kind) to each segment concurrently. |
| **Local compute** | Each segment scans its own shard CSV under `data/`, applies `WHERE`, computes a **partial** aggregate (e.g. sum & count for `AVG`). |
| **Gather / merge** | Coordinator collects all partial results and combines them with aggregation-aware math so the final value matches “as if” one big table had been scanned. |

---

## Step 1 — Segment files and mock data

- [x] Three shard files: `data/segment_01.csv` … `segment_03.csv` (paths in `coordinator.DefaultSegmentPaths`).
- [x] **`cmd/gensegments`**: writes **1,000,000** rows per file (regenerate: `go run ./cmd/gensegments`). Files are **gitignored** (~39 MiB each).
- [x] Columns: **`ID`** (unique log row id), **`robot_id`** (1–300 fleet), **`Status`**, **`Battery`**, **`Timestamp`** (RFC3339 UTC).
- [x] Conventions: statuses `Active` / `Idle` / `Charging` / `Error`; battery `0.00–100.00`; timestamps uniform in **[2026-04-23, 2026-04-30]** (see generator `tsMin`/`tsMax`).

---

## Step 2 — Coordinator: parse SQL-like query

- [x] **`internal/coordinator`**: `ParseQuery`, `Run`, `scanSegment`; CLI **`cmd/mpp`** accepts the query string as argv.
- [x] Parsed today: **`SELECT AVG(Battery) WHERE Status=<value>`** (keywords case-insensitive; status filter **exact** match to CSV). `COUNT` / `SUM` reserved for later.
- [x] Internal **`QueryPlan`** (`Agg`, `MeasureColumn`, `StatusEquals`) — segments execute the plan without reparsing SQL.

---

## Step 3 — Parallel segment execution

- [x] **`Run`** spawns **one goroutine per segment path** (three by default), each streaming its CSV.
- [x] Each worker returns a **partial** `{sum, count}` for matching rows (enough for global `AVG`).
- [x] **`sync.WaitGroup`** + mutex-collected errors; **`errors.Join`** when returning failures.

---

## Step 4 — Aggregate final answer

- [x] **`mergeAVG`**: total `sum / total count` across partials — **not** the average of segment averages (segment row counts differ, so averaging averages would bias the result).
- [x] CLI prints **one** numeric result (`%.6f`). Per-segment stats / timing not implemented (optional demo enhancement).

---

## Done / logistics

1. ~~Implement Step 1~~ — `cmd/gensegments`.
2. ~~Wire Steps 2–4~~ — `internal/coordinator`, `cmd/mpp`, `go.mod`.
3. Remote: `origin/main` on GitHub (user); global Cursor rule documents explicit Go error handling.
