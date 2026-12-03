<div align="center">

# ARTEX

AI autonomous penetration-testing system (Go backend + Next.js frontend)

<p>
  <a href="https://www.chainreactors.ai" target="_blank" rel="noopener noreferrer">
    <img src="screenshots/chainreactors.png" alt="ChainReactors" height="45" />
  </a>
</p>

</div>

---

## Screenshots

> For the full interactive experience, see the [online demo](https://artex-demo-ruoji6.vercel.app/).

| Dashboard (overview / token usage / activity stream) | Task list |
| :---: | :---: |
| ![Dashboard](screenshots/dashboard.png) | ![Tasks](screenshots/tasks.png) |

| Task · execution process (sessions / tool calls) | Exploration chain |
| :---: | :---: |
| ![Execution process](screenshots/sessions.png) | ![Exploration chain](screenshots/graph.png) |

| Findings | Assets |
| :---: | :---: |
| ![Findings](screenshots/findings.png) | ![Assets](screenshots/assets.png) |

| Asset coverage map (force-directed layout · tested highlight · node collapse/expand) |
| :---: |
| ![Asset coverage map](screenshots/assets_test.png) |

| Traffic recording | Human-in-the-loop chat |
| :---: | :---: |
| ![Traffic](screenshots/traffic.png) | ![Chat](screenshots/chat.png) |

| Agent management | LLM configuration |
| :---: | :---: |
| ![Agent](screenshots/agents.png) | ![LLM](screenshots/llm.png) |

| Intercept approval | Backend logs |
| :---: | :---: |
| ![Intercept](screenshots/intercept.png) | ![Logs](screenshots/logs.png) |


---

## Approval record details

The global "Approval records", the task-level "Intercept approval" and the approval cards in chat all support expanding to view details. The presentation structure is based on
[AegisHook's approval-detail component](https://github.com/RuoJi6/AegisHook/blob/main/web/src/components/CallDetail.vue), reusing ARTEX's own components and theme:


## Asset sync (ScopeSentry)

Supports syncing asset data directly from [ScopeSentry](https://github.com/Autumn-27/ScopeSentry), avoiding duplicate collection:

- On the "**Asset sync**" page, enter the ScopeSentry address and API key to connect the data source;
- Select the targets and asset types to sync by **project** or by **task** dimension (domain / subdomain / IP / port / site / endpoint …);
- Import in one click and merge by the company's asset scope, going straight into ARTEX's asset graph for the agent to explore.

---

## Deploy your own online demo (auto-updated with each official release)

The demo runs only the `web/` frontend, built with `NEXT_PUBLIC_MOCK=1` enabled, and needs no Go, PostgreSQL or model key. The interface uses mock data and performs no real scanning.

Release pipeline: once the official version's packages, `SHA256SUMS` and Docker image have all published successfully → the `demo` job of `release.yml` calls `demo.yml` → checks out the commit of that version tag → builds the mock frontend → deploys to a fixed Vercel production domain. Ordinary pushes to main, tag-only creations, failed releases, drafts and pre-releases do not update the demo. The demo data for new features still has to be maintained by the maintainers in `web/src/lib/mock/`.

### First-time Vercel setup

1. Create an empty project under your own Vercel account and set a name (e.g. `artex-demo-ruoji6`). Keep **Git disconnected** to avoid an automatic deploy on every commit. `web/vercel.json` also disables Git auto-deploy.
2. Under **Settings → Build and Deployment**, choose **Next.js** and Node.js **22.x**; the install command can be overridden to `npm ci`, the build command to `npm run build`, and the Output Directory left at default. **Leave Root Directory empty**: this workflow calls the Vercel CLI from the checked-out `web/` directory, so you must not add another `web` level.
3. Under the project's **Environment Variables**, add `NEXT_PUBLIC_MOCK=1`, applied at least to **Production**. Do not set `NEXT_EXPORT=1`, and do not fill in a database connection or model key.
4. Under project **Settings → General**, copy the **Project ID**; under team **Settings → General**, copy the **Team ID** (which corresponds to `VERCEL_ORG_ID`). Confirm that the production domain you plan to use appears under **Domains**.
5. Under Vercel **Account Settings → Tokens**, create a deploy token scoped to the team the project belongs to, with an appropriate expiry. Save it directly into the GitHub repository under **Settings → Secrets and variables → Actions → Secrets** with the name `VERCEL_TOKEN`. Do not write the token into the repository, the README or chat; update this secret when it expires.

On the same GitHub settings page, under **Variables**, add:

| Variable | Value |
| --- | --- |
| `VERCEL_ORG_ID` | Vercel Team ID |
| `VERCEL_PROJECT_ID` | Vercel Project ID |
| `DEMO_URL` | The fixed public production URL, including `https://`, e.g. `https://artex-demo-ruoji6.vercel.app` |

### First deploy and retries

After merging the configuration into the default branch, open **Actions → deploy-demo → Run workflow**, choose branch `main`, and leave the tag empty or fill in the current latest official version (e.g. `v0.3.21`). The workflow only accepts the latest official version that has been published and contains packages for the five platforms plus the checksum file; it can also deploy a historical official version that did not yet contain this workflow. There is no need to re-publish a release or move an existing tag.

The workflow sets this dedicated demo project's framework to Next.js, Node to 22.x, root directory to empty, install command to `npm ci`, build command to `npm run build`, ensures `NEXT_PUBLIC_MOCK=1` in the Production environment, and then binds the domain specified by `DEMO_URL`. Please use a dedicated project; subsequent deploys keep maintaining this configuration.

On success, visit the production domain and check `tag`, `commit` and `mock: true` in `/demo-version.json`. Once you have confirmed it is reachable, change the old demo links at the top of the README and in the screenshots section to your own production domain.

After that, releasing a higher version through the normal flow automatically updates the demo. If a demo deploy fails, the already-published packages and image remain valid and the old demo usually keeps serving; after fixing the settings, re-run `deploy-demo` on its own without re-publishing the whole release. When two versions publish at the same time, the deploys run serially and check latest before building and before going live, to avoid an already-stale build overwriting a newer version.

The release flow calls the deploy job directly here because a release created with `GITHUB_TOKEN` does not go on to trigger another `release: published` workflow. `demo.yml` also listens for releases published manually via the web UI, deploying after the same official-version, complete-package and latest checks; a manual retry runs `deploy-demo`.

---

## Installation

> Requires the **PostgreSQL** database; exploration requires an **LLM** (`ANTHROPIC_API_KEY` or `OPENAI_API_KEY`, which can also be set in the UI).

### Option 1: one-click install script (recommended)

```bash
git clone https://github.com/RuoJi6/ARTEX.git
cd ARTEX
./install.sh
```

The script: detects / auto-installs Docker → lets you choose **① all-Docker** or **② local build and run**:

- **① all-Docker**: enter a Postgres password (press Enter for a random one) → auto-write `.env` → `docker compose up -d`.
- **② local run**: choose the database (connect to an existing one / spin one up with Docker) → generate `config.json` → `go` compiles the embedded single binary → start.

Once installed, open **http://localhost:8787** (first visit goes to `/setup` to set the admin password).

### Option 2: Docker Compose (manual)

```bash
git clone https://github.com/RuoJi6/ARTEX.git
cd ARTEX
cp .env.example .env          # fill in POSTGRES_PASSWORD, optionally ANTHROPIC_API_KEY
docker compose up -d          # pull the ruoji6/artex image + postgres
# → http://localhost:8787
```

The image already includes common tools (ripgrep/curl/vim/npm/nmap …); `./skills` and `./data` are persisted via bind mounts.

In `.env`, `ARTEX_IMAGE=ruoji6/artex` by default, and `ARTEX_TAG=latest` uses the latest image; it can also be pinned to `v0.3.17` (full image reference `ruoji6/artex:v0.3.17`). The image supports `linux/amd64` and `linux/arm64`, and Docker automatically selects the architecture matching the host, so ARM64 Kali needs no manual build. On first deployment, change `POSTGRES_PASSWORD`; running the service needs no Docker Hub publish token.

#### Memory and process protection

- **Compose container**: `artex` uses at most **4 GiB of memory and 512 processes/threads** by default, with container swap disabled; PostgreSQL is not subject to these two limits. Adjust them via `ARTEX_MEMORY_LIMIT` and `ARTEX_PIDS_LIMIT` in `.env`. On a small-memory VPS, lower the memory limit to leave headroom for the host, the database and other services. After updating Compose or `.env`, run `docker compose up -d artex` to rebuild the container; a program-only hot update does not change the container limits.
- **Individual tool commands**: foreground/background Bash and custom commands, and Python scripts, default to **2048 MiB** of memory and a **120-second** timeout. An explicit `timeout_ms` is capped at 600 seconds (or at the operator's default, if the operator has raised it higher). Adjust with `ARTEX_TOOL_MEMORY_LIMIT_MB` and `ARTEX_TOOL_TIMEOUT_S`; setting the memory limit to `0` disables per-command memory protection. A foreground command that times out is terminated and no longer moved to the background automatically. Exceeding the memory limit returns a clear error; for an explicit background task, use `TaskOutput` to see the reason.
- **Execution mechanism**: a delegatable Linux cgroup v2 uses the kernel memory limit, and when the PID controller is enabled also applies `ARTEX_TOOL_PIDS_LIMIT` (default 256, `0` to disable). By default, subgroups are only created inside the service's own cgroup; a local deployment can use `ARTEX_TOOL_CGROUP_PARENT` to specify a parent group that an administrator has delegated and that contains the service, with the container/service limit set on that group or above it. In plain Docker the cgroup is often not writable, and no extra privilege is needed: Linux falls back to sampling the process tree's RSS plus swapped-out memory, and macOS uses RSS sampling. Sampling is not a hard limit, and some spikes may only be caught by the container limit; Windows does not support per-command memory sampling. The SDK's `Monitor` and an interactive PTY do not apply the per-command limits, and are still subject to the container limit under Compose.
- **Viewing the configuration**: the startup log and the `limits` field of `GET /api/system/metrics` (after login) show the tool limits and the execution mechanism; on Linux, for a recognizable container cgroup it reports both the memory and PID limits.

A remote MCP can be configured in system settings as either `http` (Streamable HTTP) or `sse` (legacy SSE).
A legacy SSE service usually establishes the event stream via `GET /sse` and then receives JSON-RPC requests through the service-returned
`/message?sessionId=...`; when configuring, set the URL to `/sse` and the header to
`Authorization=Bearer <token>`.

### Option 3: download the pre-built binary (Releases)

Download the zip for your platform from this repository's [Releases](https://github.com/RuoJi6/ARTEX/releases); unzipping gives you `artex` + `start.sh` (`start.bat` on Windows) + `skills/` + `config.example.json`. For Linux ARM64 (including ARM64 Kali) choose `linux-arm64`, and for x86_64 choose `linux-amd64`:

```bash
cp config.example.json config.json   # fill in the database connection
./start.sh                           # → http://localhost:8787
```

> Start with `start.sh` / `start.bat` rather than running `./artex` directly. It is a supervisor script: after the program exits, it decides whether to relaunch based on the exit code, and **the [one-click update](#option-1-one-click-update-from-the-ui-recommended) on the page relies on it to swap the binary**. If you run `./artex` directly, nothing relaunches it after an update.
> To run it persistently in the background: `nohup ./start.sh >artex.log 2>&1 &`.

### Option 4: build a single binary from source

```bash
# 1) static export of the frontend
cd web && npm ci && npm run build:static && cd ..
# 2) create the embed directory
mkdir -p server/webui/dist
# 3) copy into the embed directory
cp -r web/out/. server/webui/dist
# 4) build (-tags embedui embeds the frontend)
CGO_ENABLED=0 go build -tags embedui -o artex ./cmd/artex
./start.sh
```

### Option 5: build cross-platform release archives

`build.sh` first builds and embeds the frontend, then uses the Go linker to strip debug info and compresses the release files into zips. Release mode by default produces zips for Linux amd64/arm64, macOS amd64/arm64 and Windows amd64:

```bash
./build.sh --release
# artifacts: dist/artex-0.3.3-*.zip
```

A UPX self-extracting binary may be incompatible with some Linux kernels, virtualization environments or security policies, so it is disabled by default. You can customize targets with `ARTEX_TARGETS`; when you are sure the target environment is compatible, pass `--upx` explicitly to shrink the binary further:

```bash
ARTEX_TARGETS=linux/amd64,windows/amd64 ./build.sh --release
./build.sh --target linux/amd64 --upx
```

---

## One-click backup and migration

In **System configuration → System & account**, under the **Backup & migration** card:

- **Download backup**: generates a single `artex-backup-<time>.tar.zst` that the browser saves directly. Before exporting, pause or wait for all running/queued tasks to finish, to avoid inconsistency from file writes during export. The contents include all PostgreSQL business tables (streamed in shards within the same snapshot transaction, so tables are mutually consistent), the data directory (task workspaces, sessions, evidence, task archive packages, the MITM CA certificate, traffic and its SQLite index snapshot) and the skills directory. It excludes the system runtime logs (`server_logs`) and `jwt.key`.
- **Restore from backup**: on the new machine, first install and start ARTEX normally, then log in and upload the backup file. The server fully unpacks it and validates it against the current database structure; on success it restarts, and on restart — before any component opens the data — it swaps the data in: the database is replaced wholesale within a single transaction (on failure the original data is unchanged and the restore package is moved to `data/.restore-failed` for diagnosis), and the data directory is replaced item by item; if a file replacement fails, the process exits non-zero for the supervisor script to retry, and the business engine only starts once all replacements are complete. The card shows the result of the last restore.
- A restore **overwrites all data of the current instance**, restarts it, and stops the tasks currently running; tasks that were unfinished in the backup stay paused after the restore and must be resumed manually — they will not automatically continue sending requests to targets on the new machine. The login password, Basic Auth, LLM and other configuration all migrate with the database, so after a restore you log in with the original instance's password.
- A skill that already exists on the new machine with the same name keeps the local version (to avoid an old backup overwriting a newer built-in skill); the remaining skills are loaded from the backup.
- You can only restore to the **same or a newer version** of ARTEX; a restore is refused if the backup contains a table or column the current version does not recognize. Old paths (such as the absolute path of a task archive package) are automatically rewritten to the new data directory.
- A restore relies on `start.sh` / `start.bat` (under Docker, the image ENTRYPOINT) to restart the program, the same as the one-click update on the page.
- During a restore, reserve roughly an additional **uncompressed backup package**'s worth of temporary space on the disk holding the data directory (the unpacked database text plus files); if there is an Nginx reverse proxy in front, follow the reverse-proxy example below to relax `client_max_body_size` for `/api/system/backup/` and disable `proxy_request_buffering`.

## Updating and upgrading

> An upgrade only swaps the program, not the data: the Postgres data volume `pgdata`, `./data` (jwt.key / SQLite etc.) and `./skills` are all preserved. **The database migration does not need to be run manually** — on each startup `artex` idempotently re-runs `schema.sql` (including `ADD COLUMN` / `CREATE INDEX IF NOT EXISTS`), i.e. "restart is migrate". Backing up `./data` and the database before an upgrade is still recommended.

### Option 1: one-click update from the UI (recommended)

On the **System configuration** page (sidebar "System configuration" → `/system/settings`), in the **Version & update** card, you can check for and install a new version directly, without logging into the server.

Programs built from this repository check for updates fixedly from the latest official GitHub Release of `RuoJi6/ARTEX`, skipping drafts and pre-releases. Older official programs still point to the original author's repository, so the first switch must be a manual install of a program built from this repository; after that, releasing a higher three-segment version lets you upgrade from the page. Merely pushing main or a Git tag without publishing a Release does not produce an online-installable new version.

After clicking "Update": it downloads the release package for the current platform → compares it against the Release's `SHA256SUMS` → smoke-tests the new binary with `-h` → stages it as `artex.new` → the program exits, and `start.sh` / `start.bat` relaunches it and completes the swap. The page automatically waits for the new version to come online and then refreshes.

- **A failure does not leave a broken program**: if verification or the smoke test fails, the staged file is discarded and the current version keeps running; if the swapped-in new version fails to start 3 times in a row, it automatically rolls back to `artex.old` (the failed one is kept as `artex.failed` for diagnosis).
- **You can roll back at any time**: the previous version is kept as `artex.old`, and the card has "Roll back to previous version". Note that the database structure is not rolled back.
- **An update interrupts running tasks** — update is restart, so do it when idle.
- **Development builds do not get updates**: this is disabled when the version is `dev` or when `git describe` has a suffix, to avoid an official version overwriting a locally debugged binary.
- **Under Docker, only the program is swapped, not the image**: the playwright / nmap and other toolchains inside the image do not upgrade along with it, and after `docker compose up -d` rebuilds the container it reverts to the versions the image ships. To upgrade the image too, use `docker compose pull artex && docker compose up -d artex`.
- **Update proxy (optional)**: uses the same "address input box + save" approach as the other proxy settings. Enter a dedicated update proxy and save, e.g. `http://127.0.0.1:7897`; `http://`, `https://`, `socks5://`, `socks5h://` and username/password authentication are supported. Clearing it and saving means a direct connection, unaffected by the global proxy or the `HTTP_PROXY` / `HTTPS_PROXY` environment variables. After saving it re-checks automatically, and the version check, checksum download and release-package download use the same egress. Updates download only from GitHub domains and enforce HTTPS.
- The proxy address is accessed by the **ARTEX server**. Inside Docker, `127.0.0.1` means the container itself; when the proxy runs on the host, use a container-reachable address (on Docker Desktop usually `http://host.docker.internal:7897`) and allow the container to reach the proxy port.

### Maintainers: publish online updates via GitHub Actions

The release workflow is `.github/workflows/release.yml`. Pushing an official tag triggers a build, and you can also re-run a failed release by entering an existing tag under Actions → release → Run workflow. The tag must be `vMAJOR.MINOR.PATCH`, e.g. `v0.3.17` below; a subsequent version must be higher than the one users are running.

```bash
git push origin main
git tag v0.3.17
git push origin v0.3.17
```

The workflow pins the commit of the tag, exports the frontend with Node.js 22, compiles the frontend-embedded programs for the five platforms using the Go version specified by `go.mod`, and generates the ZIPs and `SHA256SUMS`. The AMD64 and ARM64 images are built separately on native GitHub runners, connecting to a temporary PostgreSQL to verify that the program starts, the version and the embedded frontend; once both architectures pass, it publishes the multi-arch image's version tag and `latest`. After the image publishes successfully, it uploads the full ZIPs and the checksum file, and finally makes the Release public. An already-public version cannot be overwritten — publish a new tag instead.

Maintainers must configure, under this repository's Settings → Secrets and variables → Actions, the variable `ARTEX_DOCKER_IMAGE` (Docker Hub username/image name) and the secrets `DOCKERHUB_USERNAME` and `DOCKERHUB_TOKEN` (with image-push permission). Packages are uploaded via GitHub's built-in `GITHUB_TOKEN`, and the image is pushed to Docker Hub with the above credentials. The credentials are used only for the workflow to log in and are not written into source or image. The image reference is also recorded in `.env.example` and in the Compose defaults.

### Migrating an existing Docker deployment to this repository's image

In the original deployment directory, back up `.env`, the Compose file, `data/` and the PostgreSQL data, and keep the original database volume and skills mount. Set `.env`'s `ARTEX_IMAGE` to this repository's image reference and `ARTEX_TAG` to the target version; if the old Compose still hard-codes the original author's image, you can create the following override file (merge the image configuration if an override file already exists):

```yaml
# docker-compose.override.yml
services:
  artex:
    image: ${ARTEX_IMAGE}:${ARTEX_TAG:-latest}
```

Then update only the application container:

```bash
docker compose pull artex
docker compose up -d --no-deps artex
curl --fail http://127.0.0.1:8787/api/health
docker compose logs --tail=50 artex
```

Keep using the original deployment directory and Compose project name, so that `./data`, `./skills` and the PostgreSQL data volume still point to the original data. After migration, the program checks for online updates from `RuoJi6/ARTEX`; afterwards you can update the program from the page or update the whole image with the commands above.

When migrating an existing Docker deployment for the first time, unpack the verified new ARM64 ZIP on the host, back up the original program, and then replace only `/app/artex` inside the existing container. For example, if the existing container is named `artex-artex-1`:

```bash
# Run in the download directory; verify the downloaded ZIP against SHA256SUMS first, then unzip.
sha256sum --ignore-missing --check SHA256SUMS
unzip artex-0.3.17-linux-arm64.zip
sudo docker stop artex-artex-1
sudo docker cp artex-artex-1:/app/artex ./artex-before-migration
sudo docker cp ./artex-0.3.17-linux-arm64/artex artex-artex-1:/app/artex
sudo docker start artex-artex-1
curl --fail http://127.0.0.1:8787/api/health
```

This preserves the existing database, data and skills mounts. Log in to the system configuration page to check the update source and version. A program replaced inside the container still belongs to the container's writable layer, so deleting or recreating the container loses the replacement; when a rebuild is needed, use an image that contains this repository's program. A program rollback does not roll back the database migration, so back up the database and data before upgrading.

### Option 2: one-click update script

```bash
cd ARTEX
./update.sh
```

The script first optionally runs `git pull` to fetch the latest code, then lets you choose **① Docker update** or **② local build update** (corresponding to `install.sh`):

- **① Docker**: you can specify the target image tag (Enter keeps `.env`'s `ARTEX_TAG`, default `latest`) → `docker compose pull` → `docker compose up -d` (swapping to the new image and restarting migrates automatically).
- **② local**: rebuild the static frontend artifacts → recompile `./artex` (restart the process to take effect once done).

### Option 3: Docker Compose (manual)

```bash
cd ARTEX
git pull                       # update compose / scripts (optional)
# To pin a version: set ARTEX_TAG=v0.3.17 in .env; otherwise latest is used
docker compose pull artex
docker compose up -d artex     # swap to the new image and restart → auto-migrate schema
docker image prune -f          # clean up old images (optional)
```

### Option 4: pre-built binary (Releases)

Download the new version's zip from [Releases](https://github.com/RuoJi6/ARTEX/releases), stop the old process, overwrite `artex` and `skills/` (keeping your `config.json` and `data/`), and restart:

```bash
cp -r <unzip-dir>/skills ./ && cp <unzip-dir>/artex ./
./start.sh
```

### Option 5: build from source

```bash
git pull
cd web && npm ci && npm run build:static && cd ..
mkdir -p server/webui/dist
cp -r web/out/. server/webui/dist
CGO_ENABLED=0 go build -tags embedui -o artex ./cmd/artex
# restart ./start.sh
```

---

## Configuration

**Database** (`config.json`, or override with the environment variable `ARTEX_PG_DSN`):

```json
{
  "database": {
    "host": "127.0.0.1", "port": 5432,
    "user": "artex", "password": "yourpass",
    "dbname": "artex", "sslmode": "disable"
  }
}
```

**LLM**: `export ANTHROPIC_API_KEY=sk-...` (or `OPENAI_API_KEY`), which can also be set on the "LLM configuration" page in the UI.
Optional: `ARTEX_LLM_PROVIDER` / `ARTEX_LLM_MODEL` / `ARTEX_LLM_BASE_URL` / `ARTEX_LLM_PROXY`.

**HTTP User-Agent**: the built-in WebFetch (worker / planner / main / chat), asset HTTP auto-enrichment, the egress connectivity probe, custom HTTP tools, the request repeater, GitHub self-update, and the optional `harvest_static.py` / `spider_mpa.py` by default pick at random from 20 browser UA samples, carrying no tool name. Go selects once per logical request, and redirects and WebFetch's direct-connection retry after a proxy failure reuse the same value; Python scripts select once per run, keeping the entry point, downloads and retries consistent. The random selection allows repeats and does not depend on an AI service. A fixed value can be set via `ARTEX_HTTP_USER_AGENT`; an empty or invalid value uses the random policy. When running directly, export the environment variable and restart the service; under Docker, rebuild the container after configuring `.env`. Python's `--user-agent VALUE`, and an explicit UA in the custom tool or repeater, take priority, and an explicit empty value still omits the header. The value is trimmed of leading/trailing whitespace and accepts only printable ASCII. The recording proxy preserves an existing UA and the explicit-omission semantics. UA randomization does not mean TLS, cookies or other browser fingerprints change along with it, nor does it guarantee the client is unidentifiable. This setting does not affect the browser, SDK web search, LLM / MCP / Webhook service communication, or external standalone tools; phpfinger is not included in this repository, and its `--user-agent` must be configured separately in that tool.

For the full audit scope, additional findings and the service communication not taken over, see the [HTTP Request Identity Audit](HTTP_USER_AGENT.md).

**Concurrency**: the number of work agents per task is configured in "System settings" (default 3).

**Common parameters**: `./start.sh -addr :8787 -proxy :8788` (`-addr` is frontend+API, `-proxy` is the traffic-recording proxy). The startup script passes the parameters through to `artex` verbatim.

### Optional HTTP Basic Auth access verification

Under **System configuration → HTTP Basic Auth**, enter a separate verification username and password, turn on "Enable access verification" and click "Save access verification". It is off by default and takes effect immediately on save without a restart; the password is 8 to 72 bytes and the username cannot contain a colon.

Once enabled, a visitor first completes the browser's native username/password verification and then reaches the existing ARTEX login page. The web pages, static resources and API are all protected (except the MCP server's `/mcp` endpoint, which does not go through Basic Auth and cannot be accessed with the Basic username/password, recognizing only the access token — see "MCP server" below). The GET/HEAD health check on `/api/health` also requires passing Basic Auth, returning `401` when unauthenticated; once passed it returns only `{"ok":true}`, exposing neither the application name nor the version. The health check does not additionally require an admin JWT; an external probe must be configured with the same Basic Auth credentials, e.g. `curl --fail --user 'verification-username' http://127.0.0.1:8787/api/health` entering the password when prompted. When Basic Auth is not enabled, the original credential-free liveness behavior is kept. The version is provided by `/api/version`, which requires an admin JWT, and once access verification is enabled that endpoint is also protected by Basic Auth. The Basic Auth realm for unauthenticated requests uses the generic name `Restricted`; passing access verification still requires logging into ARTEX to use the business API. For a public deployment, access over HTTPS.

When upgrading from an older frontend that still reads the version from `/api/health` to this version, the old page may not automatically detect that the upgrade is complete; just refresh the page manually after the service restarts. The new frontend uses `/api/version` for both the version display and the upgrade polling.

The configuration is persisted to the database, only the bcrypt hash of the password is stored, and the UI does not echo it back. Leaving the password empty on save means it is unchanged; disabling it keeps the credentials, for easy re-enabling. The separate HttpOnly verification cookie is valid for 12 hours and is compatible with the existing JWT and SSE. When verification expires, a background request triggers re-verification of the current page, keeping the ARTEX login state and needing no new tab; saving the configuration invalidates old verification cookies in other browsers, while the current admin's browser keeps its access. The browser may cache the Basic Auth credentials, so use a fresh incognito window to check the verification prompt.

Docker and the embedded-frontend binary support this out of the box. The auth check in `next dev` only forwards credentials to a loopback backend on the same machine (`localhost`, `127.0.0.1` or `::1`); the frontend and backend should use the same hostname. A remote development backend can still be used while verification is off; once on, access the remote service through the embedded frontend to avoid cross-origin verification-cookie issues.

If you forget the separate verification password, you can connect to the application database on the server, run the following statement and restart ARTEX to turn off this access-verification layer, then log in with your existing ARTEX account and reconfigure it:

```sql
UPDATE settings
SET value = jsonb_set(value::jsonb, '{enabled}', 'false'::jsonb)::text,
    updated_at = now()
WHERE key = 'auth.http_basic';
```

### MCP server (for external agents to orchestrate tasks)

ARTEX can act as an MCP server, letting external agents (personal assistants, bots, etc.) view tasks and findings, create tasks, and pause or resume tasks.

Note the distinction: the "System → MCP" page manages the external MCPs that ARTEX's own agent **calls**; this section is about the MCP endpoint that ARTEX **provides** to the outside.

#### Enabling and connecting

1. Turn on the switch under "System settings → System & account → MCP server". It is off by default, and when off `/mcp` returns 404.
2. In the same place, "Create token" and choose the permission scope. The token is shown only once.
3. Configure it in the agent:

| Item | Value |
| --- | --- |
| Address | `https://<your ARTEX address>/mcp` |
| Transport | Streamable HTTP (stateless, responds only with `application/json`, no SSE, no stdio) |
| Auth | Header `Authorization: Bearer artex_mcp_...` |

```bash
curl -s https://artex.example.com/mcp \
  -H 'Authorization: Bearer artex_mcp_xxx' -H 'Content-Type: application/json' \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'
```

#### HTTP Basic Auth cannot be used

`/mcp` **does not go through** HTTP Basic Auth verification, and **does not accept** the Basic username/password, the ARTEX login password, or the JWT from an admin login — only the access token.

The reason: an HTTP request has only one `Authorization` header, so an external agent cannot carry both Basic credentials and a Bearer token. Therefore:

- Even with HTTP Basic Auth enabled, `/mcp` can still be accessed directly with the access token, and Basic Auth adds no extra protection to it.
- To restrict who can connect to `/mcp`, use the "source allowlist" below rather than relying on Basic Auth.
- For public exposure, use HTTPS, since the token is sent in plaintext in the header.

#### Source allowlist

In the "Source allowlist" of the "MCP server" card, enter the source addresses allowed to call `/mcp`, one IP or CIDR per line (e.g. `203.0.113.7`, `10.0.0.0/8`, IPv6 supported). Leaving it empty means no source restriction.

- The allowlist is checked before the token: a source not on the list is rejected even with a valid token, returning `403` with the source address the server saw, to aid diagnosis.
- The allowlist applies only to `/mcp` and does not affect the web pages or the admin API, so a mistake will not lock you out of the backend.
- **Behind a reverse proxy**: here the direct connection address is always the proxy. You must enter the proxy address under "trusted proxies" for ARTEX to use the address in `X-Forwarded-For` as the source instead (taking the first address from the right that is not a trusted proxy). When no trusted proxy is set, that header is always ignored, to prevent a caller from spoofing the source. The proxy must append the real source to that header, e.g. nginx's `proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;`.
- The card shows "the source address the server currently sees for you", which you can use to confirm the trusted proxy is configured correctly.

#### Permission scopes and tools

A token can only see and call the tools within its permission scope.

| Scope | Tool | Description |
| --- | --- | --- |
| `read` | `list_tasks` | List tasks, filterable by `company_id`, `category_id`, `status` |
| `read` | `get_task` | A single task's status, runtime, number of completed targets, number of findings; use it to poll progress |
| `read` | `get_task_graph` | Overview of the task's exploration graph |
| `read` | `list_task_findings` | The task's confirmed findings (excluding raw request/response traffic) |
| `read` | `list_companies` / `list_task_categories` / `list_llm_profiles` | The companies, categories and model profiles selectable when creating a task (excluding API keys) |
| `task:create` | `spawn_task` | Create and start a task, optionally with `company_ids`, `category_id` |
| `task:control` | `pause_task` / `resume_task` / `add_task_hint` | Pause, resume, add a hint |

ARTEX has no separate "project" entity. When an agent says "a project", it corresponds to a set of tasks under some company or some task category.

Capabilities not exposed: creating/modifying custom tools, MCPs or skills; workspace file read/write; LLM keys; system settings.

#### Token restrictions

- **Restricted companies**: when checked, the token can only create tasks under these companies (it must carry `company_ids`, and the target addresses must belong to these companies' scope), and can only see and control tasks under these companies, with the rest appearing not to exist. This binds a task to a company's asset scope; it is not a network-layer block, so to hard-restrict what a task can access, combine it with asset-interception rules.
- **Maximum open tasks**: the number of tasks created by this token that have not yet finished (including paused and queued).
- **Max tasks created per hour**: counted by the number of tasks the token created in the past hour, still counted after a task is deleted.
- **Expiry** and **revocation**: revocation takes effect immediately and cannot be undone.

#### Auditing

Every tool call is logged: token, tool, parameters, success, failure reason, source address and time, including calls rejected for insufficient permission. View them under "Call audit" on the settings page, where the most recent 20,000 entries are kept.

#### Security notes

- Creating a task launches a real security test against the target, so only hand a `task:create` token to a trusted agent, and restrict companies and set limits where possible.
- Returned content such as task descriptions and finding summaries may contain text from the tested target, which is untrusted input to the agent and may carry prompt injection.
- Cross-origin browser requests carrying an `Origin` header are rejected (403), and `/mcp` sends no CORS headers.

### Reverse-proxy deployment (HTTPS / only 443 exposed)

The frontend and the API/SSE are served by the same backend port (default `:8787`), and the real-time activity stream uses a **same-origin** address by default, so **there is no need to configure `NEXT_PUBLIC_SSE_BASE`**; you can expose only 443 publicly and keep 8787 on the internal network.

SSE is a long-lived connection with continuous push, so the reverse proxy **must disable buffering**, or the browser connects but receives no events (the activity stream keeps spinning). Nginx example:

```nginx
server {
    listen 443 ssl;
    server_name your.domain.com;
    # ssl_certificate / ssl_certificate_key ...

    location / {
        proxy_pass http://127.0.0.1:8787;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-Proto $scheme;

        # SSE essentials: disable buffering, long timeout, HTTP/1.1
        proxy_buffering off;
        proxy_cache off;
        proxy_read_timeout 3600s;
        proxy_http_version 1.1;
        proxy_set_header Connection "";
    }

    # One-click backup / restore: allow large backups to stream up and down, avoiding the default 1m limit and request-body buffering
    location /api/system/backup/ {
        proxy_pass http://127.0.0.1:8787;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-Proto $scheme;

        client_max_body_size 0;
        proxy_request_buffering off;
        proxy_buffering off;
        proxy_cache off;
        proxy_read_timeout 3600s;
        proxy_send_timeout 3600s;
        proxy_http_version 1.1;
        proxy_set_header Connection "";
    }
}
```

> Only when SSE needs a different origin from the page (e.g. a separate subdomain) should you set `NEXT_PUBLIC_SSE_BASE` **at build time** (this variable is baked into the static bundle at `next build`, so setting it at container runtime has no effect).

---



## Development

### Merging duplicate findings and the unified report

The Findings page defaults to "by finding". The raw reports, the by-task and by-asset views keep their original tables, statuses and action buttons, and only merged records become an expandable finding folder. Within the same task, the Reporter decides whether records belong to the same actual defect based on the target, interface parameters, permission boundary, root cause and verification evidence, judged directly by the AI and merged automatically; merely sharing a type or name is not a basis for automatic merging. Different severity, interface, backend or read/write impact may still be the same finding; conversely, a shared login entry or token alone does not prove the same root cause. When the evidence is not enough to confirm the same root cause, the records stay separate, and no merge suggestion requiring manual confirmation is generated. The folder's `crit/high/med/low` counts are tallied from the raw records, e.g. `0/1/1/1`; the Findings page's distinct-finding count is deduplicated by folder, the severity counts are tallied from the raw reports, and the list and folder details do not show a unified rating label. The raw report content, rating, status, report and evidence are not overwritten.

Click the arrow to expand the raw records; click the folder title to view the unified report, the raw records and the merge history. If you disagree with the AI's automatic merge, you can remove a member from the folder's members; once removed, these relations will not be merged again automatically by the agent. Removing a member does not delete the original finding, and when fewer than two remain the folder is dissolved and its history kept. A finding group inherited from a task stays read-only.

A new report is produced as a standalone report by the existing Reporter and automatically checked and deduplicated. After the upgrade, the old manual-confirmation suggestion tool is automatically disabled and the run guidance refreshed, while custom prompts and trigger settings are kept; a Reporter that has been deleted or disabled is not rebuilt or enabled. For historical records, you can click "AI auto-merge" directly on the Findings page or the task detail's "Findings" tab, without manually checking findings; the system automatically queues by task for the AI to judge and complete the merge, and you can view the execution record and any failure information. A duplicate submission is automatically skipped or rejected when the same task already has a merge cleanup queued or running. Historical cleanup reuses the original reports read-only and is forbidden from overwriting an original report or attaching evidence after the fact; when an existing report is empty or stale it says so plainly and is handled separately through the report-writing flow. Before finishing, it must submit the root-cause judgment for each record (`merged` or `independent`), check the read scope, the merge status and the completeness of the unified report, and only shows complete after passing acceptance. The folder detail can regenerate the unified report; this requires an enabled Reporter and a configured available model. The judgment and writing consume model tokens, candidate retrieval first returns paginated summaries, detailed evidence is read on demand, and the target is not re-probed.

After a change to the members, report or evidence, the unified report is marked as pending update, and the actually-read version is validated on write. By default an export contains one unified report per group plus the unmerged records, with an option to "include the raw sub-reports"; when the unified report is not generated or is stale, a clear note and all the raw material are attached. The raw reports show their task, asset and time; the by-task view expands the task first and then the finding folder; the by-asset view keeps the asset tree, shows the whole folder when any member is hit, and marks the members not matching the filter when expanded. The collapsed state reads only a lightweight summary and does not load member reports. The upgrade follows the idempotent database migration at startup and needs no standalone SQL.

### Manual finding re-test

The task detail's "Re-test" tab lets you page through this task's findings, view the conclusions and evidence of each past run, and start a re-test manually. After starting, it keeps the current tab and shows a spinner and "Re-testing"; once a fix is confirmed, it updates the finding status accordingly.

Click "Re-test" in the action area of each row in the finding list, or click "Start re-test" in the "Finding re-test" area of the finding detail, and fill in the optional fix version, test conditions or restrictions; the system creates a separate re-test agent session, and after starting it keeps the current page. The flat, by-task-grouped and asset views of the list all support this entry; while a re-test runs it shows a spinner and "Re-testing", and when you want to see it, click into the corresponding session, and after it ends it reverts to "Re-test". A re-test does not require restarting the original scan task; the conclusion is one of "still reproducible", "fixed" or "cannot confirm", and each run's conclusion, evidence and session link are saved in the finding detail.

On its first startup, the new backend pre-provisions an editable "Finding re-test" (`retester`) agent, whose prompt, LLM, run budget and tools can be configured in Agent management. It uses its bound LLM by default, falling back to the global active profile when none is bound. When a re-test session completes successfully with the conclusion "fixed", the system automatically changes the finding's disposition to "fixed"; running, failed, stopped or other conclusions keep the original status. The original evidence and report are always kept. You can also pick "fixed" manually from the status dropdown. When the same finding is being re-tested, the existing session is reused, and after a stop, failure or service restart it can be started again.

In this version the history is viewed through the finding detail and the session, and is not yet included in the finding-report export or the task archive package, nor automatically linked to a traffic capture. Demo mode only generates clearly labeled mock records and does not request real targets.

### Custom IP-probe service

Under "System configuration → Traffic & security", expand "Custom IP-probe service (optional)", enter a reachable HTTP / HTTPS echo service, and click "Save probe service". The service must return a plaintext IP or JSON of the form `{"ip":"1.2.3.4"}`. Internal addresses are supported, with the restrictions on loopback, link-local and cross-host redirects preserved.

After saving, the top-bar egress IP, proxy testing, proxy-pool health checks and automatic reconnection all use this address, and it still applies after a page refresh or restart; when the custom service fails it no longer falls back to the default public service. Clearing the address and saving restores the default api.ipify.org / ifconfig.me. After a change you can also click "Test proxy" to verify it temporarily, and the test does not save the address.

### Local run and test

```bash
./dev.sh    # backend(:8787) + traffic proxy(:8788) + frontend next dev(:5173) → http://localhost:5173
```

- Backend: `go run ./cmd/artex` (without `-tags embedui` the frontend is not embedded)
- Frontend: `cd web && npm run dev` (`/api` reverse-proxied to the backend, with hot reload)
- Test: `go test ./...`
- Mock preview (no backend): `cd web && NEXT_PUBLIC_MOCK=1 npm run dev`

---

## System architecture

ARTEX is an **LLM multi-agent-driven autonomous penetration system**: a Go monolithic backend (with the Next.js frontend embedded) + PostgreSQL, with agent capabilities provided by the [`norma`](https://github.com/Autumn-27/norma) SDK (`agentcore` / `tool` / `permission` / `harness` / `memory` / `transcript`). At its core is a **dual-graph architecture**, with two autonomy mechanisms built around it: **process-level information exchange between workers** and a **planner multi-round shared todolist that stabilizes the attack chain**.

### Overall layering

```mermaid
flowchart TB
  subgraph FE["Frontend Next.js (embedded in the single binary via go:embed)"]
    UI["Dashboard · Tasks · Assets · Coverage map · Traffic · Workspace · System config"]
  end
  subgraph SRV["server (Go net/http)"]
    API["REST /api/*　JWT auth　SSE"]
    ENG["engine scheduling loop"]
    MGR["Manager　task/engine/store lifecycle"]
  end
  subgraph AG["agent (norma SDK)"]
    GO["goals　goal decomposition + scope extraction"]
    PL["planner　the planner (sole intent generator)"]
    WK["worker　executor ×N"]
    MA["mainagent　human-in-the-loop"]
  end
  subgraph DB["PostgreSQL"]
    AGRAPH["asset graph　assets / companies / task_scope"]
    EGRAPH["exploration graph　exploration_nodes / anchors / activity"]
  end
  subgraph SUB["Supporting subsystems"]
    PROXY["traffic-recording proxy　MITM + CA trail"]
    GUARD["guard / intercept　tool-approval gate"]
    ENR["enrich　DNS / HTTP async enrichment"]
    EXT["MCP · skills · memory · report"]
  end

  UI -->|HTTP| API
  API --> MGR --> ENG
  ENG --> PL
  ENG --> WK
  API --> MA
  API --> GO
  PL --> DB
  WK --> DB
  MA --> DB
  GO --> DB
  WK -->|"Bash / HTTP fully recorded"| PROXY
  WK --> GUARD
  WK --> ENR
  PL -.-> EXT
  WK -.-> EXT
  MA -.-> EXT
```

| Layer | Responsibility |
| --- | --- |
| **Frontend** | Next.js static export, embedded into the single binary via `go:embed`; visualizes tasks/assets/exploration chain/coverage map and the human-in-the-loop chat |
| **server** | `net/http` routing + JWT auth + SSE; the `Manager` hosts the lifecycle of tasks, engines and DB stores |
| **engine** | One `plannerLoop` + N worker goroutines per task; intent claiming, timeout/pause/drain |
| **agent** | goals / planner / worker / mainagent, with the `ToolSet` exposing the dual graph as LLM tools |
| **db** | The dual graph's Postgres persistence (pgx); the schema is idempotently created on each startup via `go:embed` |
| **Supporting** | Recording MITM proxy, approval gate, async enrichment, MCP/skills/memory/report |

### Dual-graph architecture: exploration graph + asset graph

The system splits "**what the target is**" and "**how far it has been tested**" into two graphs that are independent of each other yet connected through anchors:

- **Asset Graph (globally shared)**: a single cross-task source of truth for assets. Nodes are `root_domain / subdomain / ip / service / app / endpoint`, belonging to companies; the domain→subdomain→service→endpoint parent-child relationships and dedup keys are all computed by the program, and the agent only submits raw information.
- **Exploration Graph (per task)**: the "thinking and progress" process of one task. Nodes are `goal / intent / fact / finding / hint`, connected into a **lineage chain** by edges such as `spawns / derived_from / yields / proves`, answering "which direction was derived from which facts and produced what".
- **The two graphs are linked by anchors**: `exploration_anchors(node_id, asset_id)` anchors an intent/fact/finding to a concrete asset — so you can both see, from an "exploration direction", which assets it hit, and look up, from "a given asset", which intents tested it in this task and which facts they produced. This also underpins **asset test coverage** and the **asset coverage map** (in-scope assets + tested highlight).

```mermaid
flowchart LR
  subgraph EG["Exploration graph (per task · progress chain)"]
    direction TB
    G["goal"]
    I1["intent A"]
    F1["fact"]
    I2["intent B"]
    FD["finding"]
    G -->|spawns| I1
    I1 -->|yields| F1
    F1 -->|derived_from| I2
    I2 -->|proves| FD
  end
  subgraph AG["Asset graph (globally shared · source of truth)"]
    direction TB
    RD["root_domain"]
    SD["subdomain"]
    SV["service"]
    EP["endpoint"]
    RD --> SD --> SV --> EP
  end
  I1 -. anchor .-> SD
  F1 -. anchor .-> SV
  I2 -. anchor .-> EP
  FD -. anchor .-> EP
```

> Division of labor: the **planner** reads the exploration graph's situation, judges the goal, and dispatches an **intent** into the frontier only when there is a new, uncovered direction; the **worker** claims **one intent**, executes it with real tools, writes the new assets/facts/findings back to both graphs, and then stops. The asset graph is shared fact; the exploration graph is each task's progress chain.

### Engine and intent lifecycle (the closed loop of one exploration)

The engine is an **event-driven** closed loop: a change to the graph wakes the planner, the planner dispatches intents, a worker claims an intent, executes it and writes back, and the write-back triggers the next round — until the goal is proven (`prove_goal`).

```mermaid
sequenceDiagram
  autonumber
  participant EV as graph-change debounce
  participant P as planner
  participant FR as frontier intent queue
  participant W as worker
  participant PX as recording proxy
  participant DB as dual graph + activity

  EV-->>P: wake
  P->>DB: read situation (graph_overview prefetch + coverage/scope)
  P->>FR: dispatch 0..N intents (with asset_ids)
  Note over P,FR: most wakes dispatch 0 — no new direction means done
  W->>FR: claimNext claims one intent
  W->>DB: fetch the raw assets of the intent's asset_ids as initial info
  W->>PX: real tool execution (Kali / Bash / HTTP)
  PX-->>W: response (fully recorded + CA verified)
  W->>DB: write back fact / asset / finding + per-step activity
  DB-->>EV: graph change
  EV-->>P: wake again (closed loop)
```

### Process-level information exchange between workers

In a deep exploration, many valuable observations (a certain error, a response snippet, a hidden parameter) appear in one worker's **execution process** but are not necessarily written up as a formal fact. To avoid duplicated effort and let workers along the chain stand on each other's shoulders, a worker can **search across the processes of other workers**:

- `search_all_worker_traces(q)`: keyword search across **the execution processes of other works in this task** (automatically excluding the steps of your own intent), with each hit carrying an `intent_id`;
- `list_worker_traces` / `get_worker_trace(intent_id, step_ids=[…])`: first see which works have run, then fetch the full content of specific steps of a given work for a detailed exchange.

This way, even when there is no corresponding fact on the exploration graph yet, a later worker can reuse others' in-process observations — **information flows between workers at the granularity of the "execution process"**, while the boundary stays unchanged (each worker still only works the one intent it claimed).

```mermaid
flowchart LR
  WA["worker A (intent #12)"] -->|"per-step activity"| ACT[("exploration graph · activity process store")]
  WB["worker B (intent #34)"] -->|"per-step activity"| ACT
  WC["worker C (intent #56)"] ==>|"1) search_all_worker_traces(q)"| ACT
  ACT ==>|"2) hits in A/B's steps (self excluded)"| WC
  WC ==>|"3) get_worker_trace(id, step_ids)"| ACT
  ACT ==>|"4) return full process content"| WC
```

### planner multi-round shared todolist → a stable attack chain

A real attack chain is often a **multi-step sequence with dependencies** (e.g. find an injection point → obtain credentials → move laterally → escalate privileges), and dispatching all of these in parallel at once only causes chaos. The planner therefore holds a **planning todolist that is retained per task and shared across wakes**:

- The planner is event-driven — a change to the graph wakes it, but **each wake is a brand-new session**; the shared todolist lets it **record a serial exploitation chain once** and then **dispatch intents step by step across later rounds by dependency**, rather than unfolding the whole chain up front in one round;
- Each round only dispatches an intent for the next step whose "prerequisite steps are done and whose depended-on fact already exists", and updates the list as progress is made (marking steps satisfied by a fact as done).

```mermaid
flowchart TB
  subgraph TODO["Shared todolist (retained per task · resident across wakes)"]
    direction LR
    T1["1 injection point　[done]"]
    T2["2 obtain credentials　[in progress]"]
    T3["3 lateral movement　[awaiting prereq]"]
    T4["4 privilege escalation　[awaiting prereq]"]
    T1 -.prereq met.-> T2 -.-> T3 -.-> T4
  end
  R1["Round 1 wake　dispatch intent ①"] --> T1
  R2["Round 2 (① produced a fact)　dispatch intent ②"] --> T2
  R3["Round 3 (② produced a fact)　dispatch intent ③"] --> T3
```

So the attack chain still **advances stably, without duplication and without misordering** in an "event-driven + stateless session" environment — this is the key to ARTEX being able to autonomously walk through a multi-step exploitation chain.

---

## Community group

Scan the code to follow the WeChat official account **SecSentry**, and send a direct message in the account's backend to join the group.

<div align="center">

<img src="screenshots/wx.png" alt="WeChat official account SecSentry" width="480" />

</div>

---
## References

https://github.com/oritera/Cairn


## License and disclaimer

### Open-source license

This project is forked from [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX), preserving the original commit history and upstream copyright attribution, and is now maintained by [ChainReactors](https://www.chainreactors.ai). For personal learning and educational research use, this project is licensed under the **GNU Affero General Public License v3.0 (AGPL-3.0)**; the full terms are in the [LICENSE](LICENSE) file at the repository root.

This means anyone is free to use, modify and distribute this project, but **derivative works must likewise be open-sourced under AGPL-3.0**; in particular, **if you modify this project and provide it to users over a network (e.g. deployed as an online service), you must also make the corresponding complete source code available to those users**.

**Commercial use and collaboration**: if you wish to use this project in a commercial or closed-source setting free of the AGPL-3.0 open-source obligations, contact [business@chainreactors.ai](mailto:business@chainreactors.ai) for a commercial license or to discuss collaboration.

**Contribution statement**: submitting a Pull Request means you agree that your contribution may be used under both AGPL-3.0 and this project's commercial license.

**ARTEX (forked from [Autumn-27/ARTEX](https://github.com/Autumn-27/ARTEX)), maintained by [ChainReactors](https://www.chainreactors.ai)**

> ⚠️ **Important**: an open-source license itself does not restrict how the software is used. The "usage restrictions" and "disclaimer" below are the author's additional terms and solemn declaration to users — please observe them.

**ARTEX is for personal learning, code research and local technical validation only, and must not be used to launch actual testing against any online system or website.**

### Permitted scope of use

- Only for **reading, learning and researching this project's source code**, and for validating technical principles in a **locally isolated environment**;
- Suitable for non-offensive purposes such as personal learning, academic research and code review.

### Prohibitions

- **Strictly prohibited from using this tool to launch scanning, probing, exploitation or attacks against any website, online service or networked system** (whether or not authorized, and whether or not it is your own asset);
- Strictly prohibited from using this tool for any actual penetration testing, red/blue confrontation or production environment;
- Strictly prohibited from using this tool for illegal intrusion, data theft, extortion, denial of service, or any destructive or criminal activity;
- Strictly prohibited from using this tool to engage in conduct that violates the laws and regulations of your country/region.

### Compliance responsibility

Users must themselves comply with all laws and regulations of their country/region regarding cybersecurity, data protection and computer crime (in mainland China this includes, but is not limited to, the Cybersecurity Law, the Data Security Law, the Personal Information Protection Law and related judicial interpretations). **All legal responsibility and consequences arising from use of this tool rest solely with the user.**

### Disclaimer

This project is provided "AS IS", without any warranty, express or implied. The author and contributors are not liable for any direct or indirect loss, data loss, system damage or legal dispute caused by use of this tool (whether or not used appropriately). **By downloading, installing or using this project, you acknowledge that you have read, understood and agreed to all of the above terms.**

### Task intelligence

Enable **agent auto-recording** under "System configuration → Task intelligence" to view credentials, important leads and sensitive data in one place in the task detail's "Task intelligence". This switch is off by default; when off, no intelligence tool, extra field or prompt is injected into the agent, no additional summarization agent is started, and existing records can still be viewed. Enabling it increases the token usage of prompts and reports and takes effect for subsequent agent execution; an already-running session may still retain the old tool description, and once disabled the server immediately refuses new intelligence.

A worker can call `record_intelligence`, or attach an `intelligence` array to a single or batch fact in `record_fact`. The `auth` of a service submitted in this `insert_assets` call is automatically registered as an unverified credential, avoiding duplicate reporting. The task and execution node are bound by the system, and a record requires real source evidence; obtaining a credential is not the same as a successful login.

The page supports categorization, title/reporter search, status filtering, pagination, status updates and source viewing. The body and source evidence of credentials and sensitive data are shown directly in the list and detail, with no extra click to reveal. A record directly associated with a task is marked inherited and read-only; after selecting an asset on the asset page, click "Associate intelligence" to view the same record. Intelligence travels with task archiving, restore and deletion; the new archive format is v4, and v1–v3 are still readable. This feature does not automatically backfill extraction from historical sessions.
