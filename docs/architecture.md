# Architecture

Meu Mangá is a local, single-user manga downloader shipped as **one binary**
per OS (Windows `.exe`, macOS `.app`, Linux AppImage). The backend is a Go
service following **Clean Architecture**; the frontend is a TanStack Start SPA
that is built statically and embedded in the binary (`infra/webui`).

## Layers

Dependencies point inward only. Inner layers never import outer ones.

```
domain      Entities + ports (interfaces). No third-party imports.
usecase     Application logic. Depends only on domain.
adapter     Site adapters (one package per site) + the registry.
infra       IO: web client, book files (CBZ/ZIP/PDF), storage, http API, webui.
app         Composition root — wires everything (internal/app).
cmd/meumanga  Desktop entry point: tray icon, opens the browser, single instance.
```

- **domain** — `Manga`, `Chapter`, `Page`, `Job`, `Event`, and the ports:
  `Source`, `PageSink`. Pure data + interfaces.
- **usecase** — `Library` (search, chapters), `Downloader` (job queue +
  progress), `Connectors` (what the user turned on/off), `Importer`, `Settings`, and the `EventBus`. Orchestrates ports; no site or IO
  detail leaks in.
- **adapter** — each site is a package implementing `domain.Source`. `catalog` is
  the shared base for hand-picked lists (one file per chapter): `blackjack` and
  `archive` are just data on top of it. `peppercarrot` talks to the site. The
  `registry` holds all sources by id.
- **infra** — concrete implementations: `webclient` (HTTP with resume), `bookfile`
  (pages out of CBZ/ZIP/PDF), `storage` (writes JPGs), `httpapi` (REST + SSE +
  localhost guard), `webui` (embedded SPA), `opener` (default browser), `dialog`
  (native folder picker).

## The Source contract

Every site adapter implements one interface. New sites plug in without touching
`domain` or `usecase`.

```go
type Source interface {
    Info() SourceInfo               // id, name, languages, description, homepage
    Language(slug string) string    // "pt-BR", "en"
    Search(ctx, query string) ([]Manga, error)
    Chapters(ctx, slug string) (ChapterList, error)
    DownloadChapter(ctx, ch Chapter, sink PageSink) error
}
```

`Search("")` returns the whole catalogue (the home page shows it). A work belongs to
one language: a site with two languages exposes two works. `DownloadChapter`
streams each page to `sink` as it arrives; `Page.Index` is the position, since a
page may arrive after later ones. Sources resolve download URLs from their own
data, never from the request.

## Registry / normalization

The registry maps `source id → Source`. Use cases look up a source by id and
call it; they only ever see domain types. Adding a site = implement `Source` +
`registry.Register(newAdapter(...))` in `internal/app`.

## Which sites qualify

Only sources where the author or the licence allows downloading. Before adding a
work, check the licence on the **author's own page** — the Internet Archive has
many commercial manga wrongly tagged as free, so `archive` is a fixed list, never
an open search. `Manga` carries `author`, `license` and `licenseUrl`, and the UI
shows them, because the licences require credit. Do not bypass access controls
(challenges, encrypted readers, logins).

## Connectors and languages

`usecase.Connectors` wraps the registry with the user's choices, kept in the
SQLite `kv` table as what is **off** (`disabled_sources`, `disabled_languages`), so
new connectors and languages start on. A disabled language disappears from
`/api/sources` and search, and `Library.Chapters` / `Downloader.Enqueue` refuse it;
queued jobs finish. The last enabled language cannot be turned off.

## Files: web client and books

`webclient.Open` returns a stream that reconnects with `Range` when the connection
drops or stalls (60 s without data). `429` becomes a `domain.BlockedError`.

`bookfile.Reader.Book` spools a CBZ/ZIP/PDF to a temp file and yields its pages in
natural order, as JPEG (JPEGs are kept byte for byte). PDFs go through `pdfcpu`: it
extracts the page **images**, it does not render, so text/vector PDFs are refused.
`bookfile.Reader.ZippedPDF` handles the 400 MB Black Jack volumes without storing
them: see [sites/blackjack.md](sites/blackjack.md).

## HTTP + SSE API (`127.0.0.1:8080`)

The server only listens on loopback. `httpapi/guard.go` also rejects a non-local
`Host` (DNS rebinding), a non-local `Origin` and cross-site requests to `/api`
without one, so a website open in the browser cannot drive the local API.

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/api/ping` | `{app, version}` — cheap liveness check (single instance) |
| GET | `/api/health` | `{status, version, block}` |
| POST | `/api/quit` | shuts the app down (same as **Encerrar** in the tray); open tabs get an `app_quit` SSE event and close |
| POST | `/api/uninstall` | shuts down and uninstalls (same as **Desinstalar** in the tray): removes the app dir and the program, keeps the downloaded manga; tabs get `app_uninstall` |
| GET | `/api/update` | `{current, latest, available, url}` — latest GitHub release, cached 6 h |
| GET | `/api/sources` | active connectors: `[{id, name, languages, description, homepage}]` (only enabled languages) |
| GET | `/api/connectors` | all connectors, plus `enabled` and `enabledLanguages` |
| PUT | `/api/connectors` | body `{enabled}` — all at once |
| PUT | `/api/connectors/{id}` | body `{enabled}` |
| PUT | `/api/connectors/{id}/languages/{lang}` | body `{enabled}` |
| POST | `/api/import?title=&volume=&chapter=` | raw file body (CBZ/ZIP/PDF) → `{pages}`; `409` if the chapter exists |
| GET | `/api/search?source=&q=` | `[{source, mangaId, slug, title, thumbUrl, rating, status, demographic, year, url, language, author, license, licenseUrl, synopsis}]`; empty `q` = whole catalogue |
| GET | `/api/manga/{source}/{slug}/chapters` | `{manga, chapters:[{id, number, title, url, date, volume, sizeMb}]}` |
| POST | `/api/downloads` | body `{source, slug, title, chapters[]}` → `{jobId}` |
| GET | `/api/downloads` | job summaries |
| DELETE | `/api/downloads` | clear all finished jobs from history → `{removed}` |
| GET | `/api/downloads/{jobId}` | job detail (per-chapter status) |
| DELETE | `/api/downloads/{jobId}` | cancel a running job |
| POST | `/api/downloads/{jobId}/retry` | re-enqueue only the not-completed chapters → `{jobId}` |
| POST | `/api/downloads/{jobId}/remove` | drop a job from history (files on disk are kept) |
| POST | `/api/preview` | body `{source, chapter, count}` → `{images:[data:image/jpeg;base64,...]}` — first N pages as JPEG thumbnails |
| GET | `/api/events` | SSE stream of `{type, jobId, chapterNumber, page, totalPages, message, status}` |

`type` ∈ `progress` | `chapter_done` | `job_done` | `error`.

`/api/health` also returns a `block` object (or `null`): the active temporary block
(`{active, until, rawTime, message}`), when a site answered `429`.

## Persistence & rate-limit block

Two concerns survive a restart, both in a local SQLite DB
(`meumanga.db` in the app data dir, `infra/jobstore`):

- **History** — every `Job` (per-chapter status + volume covers) is saved on each
  state change. On boot the `Downloader` reloads it; jobs left "running" are
  downgraded to failed so the UI can offer **redo the missing chapters** (`Retry`
  rebuilds a request from the not-completed tasks only). Removing a job deletes
  the history row; the downloaded JPEGs on disk are untouched. Finished jobs can
  be wiped in bulk (`ClearHistory`), and jobs older than
  `MM_HISTORY_RETENTION_DAYS` (default 30, 0 = keep forever) are pruned on boot.
- **Block window** — a shared `domain.RateGate` holds the wait a site asked for. It
  is tripped by a `BlockedError`, persisted, and consulted by the `Downloader`,
  which waits and resumes by itself.

A jittered `ChapterDelay` between chapters (`MM_CHAPTER_DELAY_MS`) paces
downloads so the sites are not hammered.

## Frontend

TanStack Start (React 19) in **SPA mode**: `vite build` emits static files
(`dist/client`), copied into `app/backend/internal/infra/webui/dist` and embedded
with `go:embed`; unknown routes fall back to `index.html`. The client calls the
API on the same origin. In dev (`make localhost`) Vite serves on `:3000` with HMR
and proxies `/api` to the backend. It consumes the SSE stream for live progress
and shows a banner when `/api/health` reports a block.

## Desktop app & release

`cmd/meumanga` starts the server, opens the default browser and shows a tray
icon (`fyne.io/systray`): a header with the version (opens the Releases page,
flags a newer release), the status line, **Abrir**, the desktop shortcut
(Windows), **Abrir pasta do app**, **Desinstalar Meu Mangá…** and **Encerrar**.
Menu icons are Lucide glyphs rendered to `assets/menu` by
`scripts/tray-icons.mjs` (template images on macOS, tinted elsewhere). A second
launch just opens the browser on the running instance (`/api/ping`), unless its
version differs: then the new one stops the old and takes over. `--quit` stops
it (the Windows installer uses this). Uninstall runs after `Shutdown`: on
macOS/Linux in-process (removes the `.app` bundle / AppImage / binary and the
app dir); on Windows a detached hidden PowerShell waits for the process to exit,
runs the Inno uninstaller silently when present, then deletes the app dir,
the portable `.exe` and the shortcuts. The app data dir (`config.DefaultDataDir`) is
`%LOCALAPPDATA%\MeuManga` on Windows, `~/Library/Application Support/MeuManga`
on macOS and `$XDG_DATA_HOME/meumanga` on Linux; the legacy `~/.meumanga` is
migrated once on start. Logs go to `meumanga.log` there. On Windows the
package is an Inno Setup wizard (`installer/windows/setup.iss`, art from
`cmd/wizardart`) installing per-user into that same dir, plus a portable zip.
`scripts/package.sh` builds the per-OS package; the
`release` workflow runs it on Windows, macOS and Linux runners on every push to
`main` and publishes a GitHub Release tagged from `VERSION`.

## Data flow (download)

```
UI → POST /api/downloads → Downloader enqueues Job
Downloader → Source.DownloadChapter → webclient → bookfile (when it is a book)
          → PageSink → storage writes NNN.jpg  → EventBus → SSE → UI progress
```
