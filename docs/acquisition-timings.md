# Diagnosing slow music acquisitions

A music acquisition uses a single worker. Time queued behind another item is
separate from time inside an attempt. A retry's backoff is not included in the
reported queue wait.

The detail endpoint for an existing download adds a `timing` object to new
history events. It reports a phase, optional provider, one-based attempt,
duration in milliseconds and outcome. These entries do not include media URLs,
credentials, song metadata or raw tool logs. Older history entries do not
acquire timing data retroactively. A timed-out job records a timeout summary;
an interrupted phase is logged at debug level rather than extending a stop or
cancel to write history.

Use these phases to locate a delay before changing any settings:

- `queue_wait`: wait after the item is eligible for the worker.
- `tools`: resolve/check media executable versions and bind them for the attempt.
- `provider_search`: each provider search separately, including metadata
  expansion and any waits inside that provider. A rejected or failed search
  can precede a later provider.
- `resolve_url`: initial direct-link metadata, if provided.
- `download`: the downloader call, including any repeated media resolution,
  transfer and postprocessing (such as remuxing or thumbnail embedding).
  It is not a pure bandwidth measurement.
- `probe`, `tagging`, and `import`: local verification, metadata writing and
  library file/index work, respectively.
- `attempt_timeout`: overall elapsed time for an attempt that reached its cap.

The timings do not change provider ordering, candidate acceptance, retries,
rate handling, or parallelism. When sharing a report, the timing objects alone
are enough; no titles, paths, URLs or raw error texts are needed.
