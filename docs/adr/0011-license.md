# 0011 — MIT license

- **Status:** Accepted
- **Date:** 2026-12-19

## Context

Audiofonyx had no license, which made redistribution and external contributions legally ambiguous. The code was written from scratch; no code from other projects was copied.

## Decision

License Audiofonyx under the **MIT License** (SPDX: `MIT`). The repository root contains `LICENSE` with `Copyright (c) 2026 Audiofonyx contributors`. Contributions are accepted under the same license.

## Consequences

- Positive: simple, permissive, widely understood; self-hosters and downstream tools can reuse it, including in proprietary products, provided the copyright notice and permission notice are retained.
- Negative: downstream forks are not required to publish their changes or keep derived server offerings open; there is no explicit patent grant (unlike Apache-2.0).
- The project can still evolve its own trademarks/branding separately; the MIT license does not grant trademark rights.
