# 0003 — SQLite without CGO

- **Status:** Accepted
- **Date:** 2026-12-18

## Context

SQLite is the natural database for a small self-hosted server: a single file, no server process, good enough concurrency with WAL. The Go binding choice determines whether `CGO_ENABLED=0` static builds and trivial cross-compilation remain possible.

## Decision

Use **`modernc.org/sqlite`**, the pure-Go translation of SQLite, with the DSN pragmas `busy_timeout=5000`, `journal_mode=WAL`, `foreign_keys=ON`, `synchronous=NORMAL`. The scaffold keeps **one open connection** (`MaxOpenConns(1)`) to serialize access and avoid `SQLITE_BUSY`.

Schema changes are embedded SQL files in `internal/database/migrations`, named `<version>_<description>.sql`; the migrator applies each pending file and its bookkeeping row in one transaction. Schema ownership stays in one package.

## Consequences

- Positive: no C toolchain needed, cross-compiles for linux/amd64 and linux/arm64 from any OS, one static binary.
- Negative: the translated SQLite is slower than the C library on write-heavy workloads. For our workload (small batches, WAL, short transactions) it should be sufficient; benchmark before changing anything.
- FTS5 is expected to be available in the driver (verify explicitly in the migration test when search lands).
- One connection means reads queue behind writes. Introduce a read pool only after profiling shows contention and after adding the corresponding tests.

## Alternatives considered

- **`mattn/go-sqlite3`**: mature and fast, but requires CGO and complicates cross-compilation.
- **PostgreSQL**: unnecessary operational weight for a single-user home server; would break the "no external services" promise.
- **Bolt/Badger**: no SQL, weaker ad-hoc querying and no natural FTS story.
