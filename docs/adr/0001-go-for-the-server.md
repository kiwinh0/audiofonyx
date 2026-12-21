# 0001 — Go for the server

- **Status:** Accepted
- **Date:** 2026-12-18

## Context

Audiofonyx is a long-running self-hosted server that does HTTP, SQLite, job scheduling, file work and subprocess orchestration (`yt-dlp`, `ffmpeg`). The work is mostly I/O-bound. It must produce a small static binary, cross-compile for Linux amd64/arm64, and stay easy to reason about for a small team. The heavy lifting lives outside the process.

## Decision

The server is written in **Go 1.27+**, using `net/http`, `log/slog`, `database/sql` with `modernc.org/sqlite`, and `go:embed` for the web build. CGO is disabled for release builds.

The performance/memory argument is not "Go is lighter than Rust". It is that **either is far below the external tools and the real memory hogs are design choices**. A 2026 Raspberry Pi 5 benchmark of SQLite-backed CRUD APIs measured Rust at ~7 MB weighted peak RSS and Go at ~20 MB; both are far below what `yt-dlp`/`ffmpeg` consume during a job.[^1] Go wins on iteration speed, simple concurrency, subprocess handling and trivial cross-compilation.

## Consequences

- Positive: fast builds, a single dependency-free binary, simple `os/exec`, easy static cross-compilation, a large stdlib.
- Negative: garbage collector pauses must be watched under heavy streaming; errors are verbose; the type system is less expressive than Rust's.
- Boundary rule: if a later CPU-bound component (audio analysis, fingerprinting) becomes a measured bottleneck, isolate it and write a new ADR. Do not rewrite the server.
- `CGO_ENABLED=0` means no C-based SQLite driver. See ADR 0003.

## Alternatives considered

- **Rust**: better memory control and types, but slower iteration and more async/FFI friction for a control plane dominated by I/O and external processes.
- **C# / .NET Native AOT**: credible (the same benchmark measured ~48 MB peak RSS); rejected for this team because it adds a different platform ecosystem and some NativeAOT library constraints for no decisive advantage.
- **Elixir/Phoenix**: excellent real-time UI story, but a larger baseline footprint and a weaker audio/tagging ecosystem.
- **Python/FastAPI or TypeScript/Bun as the server**: fastest to prototype, but their memory profile is the thing this project exists to avoid.

[^1]: Oliveira, W. *Throughput per Megabyte: A Pilot Benchmark of Language-Stack Efficiency for Self-Hosted HTTP Services on a Raspberry Pi 5* (2026), arXiv:2609.11932. Pilot: one device, a simple CRUD workload; use it for order-of-magnitude context, not as a prediction for a media server.
