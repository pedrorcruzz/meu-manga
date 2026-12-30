# Testing

## The rule

Tests live next to the code (`*_test.go`, versioned) and run in CI on Linux,
Windows and macOS. The target is **90%** coverage on the pure packages.

```
make test        # go test ./...
make cover-gate  # coverage on pure packages, fails below 90%
make cover       # opens the HTML coverage report
```

## Strategy

Unit tests are fast and hermetic — **never hit a live site**. Depend on ports and
mock them:

- **`domain.Source`** — fake adapter returning canned `Manga`/`Chapter`/pages, to
  test `usecase` (search, languages, the download queue, cancellation, events).
- **`Fetcher` / book readers** — fakes that record URLs, to test the adapters.
- **`webclient`** — `httptest` servers that drop, stall or refuse the connection.
- **`bookfile`** — CBZ/ZIP/PDF built in memory; the image width identifies the page.
- **`storage`** — write to `t.TempDir()` and assert files, names, ordering.

### What to cover hard

- `infra/webclient` — resume, stall, `429`/`404`/`5xx`, cancellation.
- `infra/bookfile` — page order, repeated pages, truncated files, no leftovers in the
  temp dir.
- `usecase/connectors` — languages off are enforced in search, chapters and enqueue.
- `usecase/download` — queue, per-chapter progress, cancellation, error paths,
  event emission.
- `httpapi` — handlers via `httptest` (routing, status codes, JSON shapes, SSE
  framing).

### Hard to unit-test

`infra/dialog` (native picker) is a thin IO shell: keep logic out of it. Check a new
connector against the real site by hand (search, chapters, one full download) before
a release.

## Frontend

`make check` runs `tsc --noEmit`. Component/logic tests can be added with Vitest;
keep the API client types aligned with the backend contract.

## Conventions

- Table-driven tests, `t.Run` subtests, `testdata/` fixtures for captured
  payloads. Run `go test -race` for anything concurrent.
