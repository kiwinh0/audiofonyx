# Contributing

Thanks for wanting to help. Audiofonyx is at the foundation stage; correctness and clear boundaries matter more than feature count.

1. Read [docs/architecture.md](docs/architecture.md), [docs/scope.md](docs/scope.md), [docs/development.md](docs/development.md) and the [ADRs](docs/adr/).
2. Discuss behaviour changes in an issue before writing a large patch.
3. Follow the conventions in `AGENTS.md`: `#lib` imports, `resolve()` links, token colours, English code/docs, Spanish UI copy, no unrequested placeholders described as complete.
4. Run `make fmt && make test && make lint` (and `make build` if you touched embeds or server startup).
5. Add or update tests with the behaviour. Add an ADR for architecture-changing choices.
6. Keep commits focused; Conventional Commits (`feat:`, `fix:`, `docs:`, …) are welcome.

Do not add a new language runtime, database, broker or framework without an accepted ADR. Do not copy source code from other projects; Audiofonyx is MIT-licensed (see `LICENSE`) and contributions are accepted under the same license.
