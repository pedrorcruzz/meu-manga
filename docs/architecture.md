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
infra       IO: browser (rod), cookies, session, http client, storage, http API, webui.
app         Composition root — wires everything (internal/app).
cmd/meumanga  Desktop entry point: tray icon, opens the browser, single instance.
```

- **domain** — `Manga`, `Chapter`, `Page`, `Job`, `Event`, and the ports:
  `Source`, `SessionProvider`, `PageSink`. Pure data + interfaces.
- **usecase** — `Library` (search, chapters), `Downloader` (job queue +
  progress), `Settings`, and the `EventBus`. Orchestrates ports; no site or IO
  detail leaks in.
- **adapter** — each site is a package (e.g. `adapter/sakura`) implementing
  `domain.Source`. The `registry` holds all sources by id and hands them to the
  use cases. Normalization happens here: whatever a site returns is mapped to
  the domain types so every source looks identical upstream.
- **infra** — concrete implementations: `browser` (headless Chromium via rod),
  `cookies` (finds + decrypts `cf_clearance` in any installed Chromium),
  `session` (picks the cookie + the User-Agent the site accepts with it, or a
  pasted cookie), `httpclient` (Chrome TLS fingerprint), `storage` (writes
  JPGs), `httpapi` (REST + SSE + localhost guard), `webui` (embedded SPA),
  `opener` (default browser), `dialog` (native folder picker).

## The Source contract

Every site adapter implements one interface. New sites plug in without touching
`domain` or `usecase`.

```go
type Source interface {
    Info() SourceInfo
    Search(ctx, query string) ([]Manga, error)
    Chapters(ctx, slug string) (ChapterList, error)
    DownloadChapter(ctx, ch Chapter, sink PageSink) error
}
```

`Search` is expected to be cheap (plain HTTP where possible). `Chapters` and
`DownloadChapter` may drive a browser page. `DownloadChapter` streams each page
to `sink` as its bytes arrive, in order — the use case saves + reports progress.

## Registry / normalization

The registry maps `source id → Source`. Use cases look up a source by id and
call it; they only ever see domain types. Adding a site = implement `Source` +
`registry.Register(newAdapter(...))` in `internal/app`.

## Cloudflare strategy (why a browser)

Sakura sits behind Cloudflare Turnstile. CDP automation (rod/Playwright) is
fingerprinted and loops forever even with a manual solve — the browser binary
does not matter. So we do **not** try to beat the challenge with automation.

Instead we reuse the session from the user's real browser (any Chromium:
Chrome, Edge, Brave, Opera/Opera GX, Vivaldi, Arc, Dia, Chromium):

1. The user solves Turnstile once by visiting the site in their browser. This
   mints `cf_clearance` (+ `PHPSESSID`) in that browser's cookie store.
2. `infra/cookies` scans every installed Chromium and profile (including the
   profile-less root used by Opera), skips expired cookies, picks the **most
   recent** `cf_clearance` and decrypts only that one (macOS Keychain / Linux
   Secret Service + `peanuts` / Windows DPAPI + AES-GCM). The 32-byte domain
   hash prefix is stripped only when the DB `meta.version >= 24`.
   Windows Chrome 127+ / Edge use **App-Bound Encryption (`v20`)**, which no
   other program can open; that is reported as `app_bound` and the UI offers
   another browser or pasting the cookie by hand.
3. `cf_clearance` is bound to the **User-Agent** that solved it. `infra/session`
   builds candidates — the UA derived from the browser's `Last Version` file and
   OS, the UA reported by the browser that opened the app
   (`POST /api/session/ua`), and a default — probes the search endpoint with each
   and caches the one that gets `200`. `MM_USER_AGENT` forces a single UA.
4. **Search** and other static requests use `infra/httpclient` — a Go HTTP
   client with a Chrome TLS fingerprint (`bogdanfinn/tls-client`) carrying the
   cookie + matching User-Agent. A real `403` invalidates the cached session.
5. **Chapter listing + reader** need anti-scraping tokens the site's JS
   generates. `infra/browser` launches headless Chromium (the installed one when
   found), injects the same cookie + UA, and lets the page's own JS run. Image
   bytes are captured via the CDP **Fetch domain at the response stage**.

When `cf_clearance` expires, the user revisits the site to refresh; the backend
re-reads it within seconds. See [sites/sakura.md](sites/sakura.md).

## HTTP + SSE API (`127.0.0.1:8080`)

The server only listens on loopback. `httpapi/guard.go` also rejects a non-local
`Host` (DNS rebinding), a non-local `Origin` and cross-site requests to `/api`
without one, so a website open in the browser cannot drive the local API.

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/api/ping` | `{app, version}` — cheap liveness check (single instance) |
| GET | `/api/health` | `{status, version, session:{valid, source, reason, browser, manual, detail}, block}` |
| POST | `/api/session/ua` | body `{userAgent}` — UA of the browser that opened the app |
| POST | `/api/session/manual` | body `{cfClearance, userAgent}` — paste a cookie (probed before saving) |
| DELETE | `/api/session/manual` | drop the pasted cookie |
| POST | `/api/quit` | shuts the app down (same as **Encerrar** in the tray); open tabs get an `app_quit` SSE event and close |
| POST | `/api/uninstall` | shuts down and uninstalls (same as **Desinstalar** in the tray): removes the app dir and the program, keeps the downloaded manga; tabs get `app_uninstall` |
| GET | `/api/update` | `{current, latest, available, url}` — latest GitHub release, cached 6 h |
| GET | `/api/sources` | `[{id, name}]` |
| GET | `/api/search?source=&q=` | `[{source, mangaId, slug, title, thumbUrl, rating, status, demographic, year, url}]` |
| GET | `/api/manga/{source}/{slug}/chapters` | `{manga, chapters:[{id, number, title, url, date}]}` |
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

`/api/health` also returns a `block` object (or `null`): the active temporary
rate-limit block (`{active, until, rawTime, message}`), distinct from the
Cloudflare session.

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
- **Block window** — a shared `domain.RateGate` holds the site's temporary block
  (see [sites/sakura.md](sites/sakura.md)). It's tripped by a `BlockedError`
  surfaced from `browser.Goto`, persisted, and consulted by `Library.Chapters`,
  `Previewer.Preview` and `Downloader.Enqueue`/`run` to short-circuit new work
  until the release time — the HTTP layer maps it to `503`.

A jittered `ChapterDelay` between chapters (`MM_CHAPTER_DELAY_MS`) paces
downloads to reduce how often the block triggers.

## Frontend

TanStack Start (React 19) in **SPA mode**: `vite build` emits static files
(`dist/client`), copied into `app/backend/internal/infra/webui/dist` and embedded
with `go:embed`; unknown routes fall back to `index.html`. The client calls the
API on the same origin. In dev (`make localhost`) Vite serves on `:3000` with HMR
and proxies `/api` to the backend. It consumes the SSE stream for live progress
and shows a session badge/banner driven by `/api/health`.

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
Downloader → Source.DownloadChapter → browser page → capture image bytes
          → PageSink → storage writes NNN.jpg  → EventBus → SSE → UI progress
```
