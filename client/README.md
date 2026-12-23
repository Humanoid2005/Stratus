# Client (UI) — Stratus

A React + TypeScript + Tailwind web UI for the object store, laid out like a cloud drive:
- a sidebar with the bucket tree
- folder cards and file tables
- a right-hand info panel
- drag-and-drop uploads with a progress queue
- a live admin dashboard for the cluster

Icons come from `lucide-react`; the font is Inter.

See [FRD.md](../documentation/FRD.md) for the requirements each screen covers.

## Folder structure

```
src/
  main.tsx, App.tsx            entry; shows AuthPage until signed in, then AppShell
  api/                         one module per API area; http.ts adds the key, parses errors, tracks upload progress
  models/                      types.ts (API shapes), view.ts (which screen is shown)
  context/                     AuthProvider (current user; the session is an HttpOnly cookie it never sees), useAuth();
                               DialogProvider + useDialog() (confirm, prompt, choose, pick location);
                               PreviewProvider + usePreview() (full-screen file viewer)
  hooks/                       useAction, useBuckets, useObjects, useUploads, useFileActions, useFolderActions,
                               useClusterStatus
  pages/                       HomePage, BucketPage, FilesPage, SharedPage, KeysPage, AuthPage;
                               admin: ClusterPage, AdminBucketsPage, UsersPage
  components/
    layout/                    AppShell, Sidebar, PageHeader (breadcrumbs), PageBody (content + side panel)
    files/                     FolderCard, FileTable, FileIcon, DropZone, UploadButton, UploadQueue, SharePanel,
                               InfoPanel, FileDetails, FolderDetails, BucketDetails, LocationDialog, TagEditor,
                               NewBucketButton, StorageOverview
    admin/                     HealthRing, StatCard, WorkerCard, ChunkMap
    ui/                        Button, TextInput, Alert, Modal, Dialog, Primitives (Panel, Pill, ProgressBar, Avatar, EmptyState)
  utils/                       formatting, file categories and virtual folders, dropped-folder walking, status colours
```

## Screens

| Screen | What it shows | Requirements |
|---|---|---|
| Sign in | Two tabs: **Log in** (username or email + password) and **Create account** (username, email, mobile number, password, then logged straight in). The app uses a login session, never an API key | FR-U01, FR-U01a |
| Home | Storage used by file type (stacked bar + cards), bucket folders (the largest is highlighted), recent uploads. Drop files anywhere to upload to the personal bucket | FR-U16, FR-U17, FR-U25 |
| Bucket | Breadcrumbs, search, folders made from `/` in object names (double-click to open; New folder saves an empty `name/` marker so it stays), Upload / Upload folder (or drop files and folders), and a file table. Selecting a folder (or opening one) shows its panel: download as zip, rename, move, delete and share. Files get rename and move too. The info panel shows usage, quota, **people with access** and sharing by username or email (owners) and delete | FR-U09 to FR-U15, FR-U16, FR-U24, FR-U26, FR-U35 to FR-U39, FR-U41, FR-U42 |
| File info | Opens when a file is selected: properties, SHA-256 (chunk count for admins), tags (custom metadata) that can be added without re-uploading, **Share this file** (READ/WRITE by username or email, for the uploader and bucket owners), download and delete | FR-U21, FR-U24, FR-U27, FR-U28, FR-U31, FR-U33 |
| All files | Every readable file across buckets, name-prefix search and type filters | FR-U25, FR-U26 |
| Shared with me | Folders and files other people shared with you, with who shared each one and when | FR-U34, FR-U40 |
| Preview (any list) | Double-click a file (or the eye button / Preview) to view images, video, audio, PDFs and text full-screen | FR-U44 |
| API keys | Empty until you create a key here (password confirm) for scripts and tools; shown once. Revoke keys | FR-U03 to FR-U07 |
| Cluster (admin) | Live view, refreshed every 3 s; see below | FR-A07, FR-A08 |
| Buckets (admin) | Every bucket's owner, file count, usage and quota (editable, in MB); no file names or contents | FR-A06 |
| Users (admin) | Accounts with role, active keys and personal bucket; delete (also deletes their buckets and files) | FR-A03, FR-A04 |

Buttons follow your permission (`GET /access`): without WRITE you see no upload, new-folder, rename, move,
delete or tag form, and breadcrumbs above a folder shared with you are not links (FR-U45). Uploading a name
that exists asks Replace / Keep both / Skip (FR-U43).

Admins have no special access to files (FR-A02): their sidebar, All files and Shared with me show only what
was shared with them, like anyone else. The admin pages show usage and health only.

The Cluster page shows:
- a replication-health ring
- objects, logical vs physical bytes, and workers alive
- an issues banner
- a card per worker with a heartbeat indicator
- a **chunk placement map**: chunks × workers across the cluster, coloured by copy state, unhealthy chunks
  first; objects show only as an 8-character ID prefix, never by name

The map is meant for failure demos. Stop a worker: its column turns red and its copies fade. Repair then
adds new copies on the other workers within about 10 s. When the worker comes back, the extra copies
disappear.

## Uploads

Upload uses `XMLHttpRequest`, so per-file progress can be shown; `fetch` cannot report upload
progress. Files go to the current bucket and folder. A file dropped into `reports/2024/` is stored with
the name `reports/2024/<file>`.

## Talking to the API

All calls go to the relative path `/api/v1`:
- **In development,** Vite proxies `/api` to `VITE_API_TARGET` (default `http://localhost:8080`).
- **In Docker Compose,** the root [nginx](../nginx) service serves the built `dist/` and proxies `/api/` to `request-service:8080`. Request and response buffering are off, so large files stream through.

## Run

```bash
npm install
```

```bash
npm run dev
```

```bash
npm run build
```

There is no separate client image: [nginx/Dockerfile](../nginx/Dockerfile) builds this folder with Node and
serves `dist/` from nginx (multi-stage). See the root README for Docker Compose.
