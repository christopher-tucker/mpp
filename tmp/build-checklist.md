# MPP CLI — build checklist

A working plan for the Go tool that simulates a distributed query across three **segments** (local “shards”). The **scatter-gather** pattern is the backbone: the coordinator **scatters** the same logical query to every segment in parallel; each segment answers using only its local data; the coordinator **gathers** partial answers and **aggregates** them into one global result.

---

## Scatter–gather (reference)

| Phase | What happens |
|--------|----------------|
| **Scatter** | Coordinator parses the SQL-like request once, then sends the same plan (filter + aggregation kind) to each segment concurrently. |
| **Local compute** | Each segment scans its own `data.csv`, applies `WHERE`, computes a **partial** aggregate (e.g. sum & count for `AVG`). |
| **Gather / merge** | Coordinator collects all partial results and combines them with aggregation-aware math so the final value matches “as if” one big table had been scanned. |

---

## Step 1 — Segment folders and mock data

- [ ] Create three directories (e.g. `segment1`, `segment2`, `segment3`) at agreed paths under the repo.
- [ ] In each segment, add `data.csv` with **1,000,000** rows of mock robot logs.
- [ ] Columns: **ID**, **Status**, **Battery**, **Timestamp** (header row + consistent CSV formatting).
- [ ] Define conventions: valid `Status` values (e.g. `Active` / `Idle` / …), `Battery` numeric range, timestamp format.

---

## Step 2 — Coordinator: parse SQL-like query

- [ ] Implement a **Coordinator** entry (function or small package) that accepts a string query, e.g. `SELECT AVG(Battery) WHERE Status=Active`.
- [ ] Parse (at minimum) **aggregation** (`AVG`, and optionally `COUNT` / `SUM` if we want symmetry) and **WHERE** equality on `Status` (and extensibility notes for later).
- [ ] Produce an internal **query plan** (struct) the segments can execute without reparsing raw SQL.

---

## Step 3 — Parallel segment execution

- [ ] Coordinator **spawns three goroutines** (one per segment), each loading/querying its segment’s `data.csv`.
- [ ] Each goroutine returns a **partial result** sized for the aggregation (e.g. for `AVG`: sum + count for matching rows).
- [ ] Use channels, `sync.WaitGroup`, or errgroup-style pattern so all segments finish (or fail) before merge.

---

## Step 4 — Aggregate final answer

- [ ] Coordinator **merges** the three partial results using correct aggregation semantics:
  - [ ] **AVG**: weighted merge from partial sums and counts across segments.
  - [ ] Document why naive “average of averages” would be wrong (different denominators per segment).
- [ ] Print or return the single final answer (and optionally timing / per-segment stats for demos).

---

## After approval

1. Implement Step 1 (data generation script or Go generator — decide tooling).
2. Wire Steps 2–4 in Go (`go.mod`, CLI binary, README optional unless requested).
