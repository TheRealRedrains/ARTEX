# Changelog

Notable changes to this project are recorded in this file. The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

## [0.3.32] - 2026-11-27

### Added and Improved

- Finding merging is now decided and completed automatically by the AI (#189): the manual checkbox selection and pending-suggestion step are gone, the `suggest_finding_merge` tool is disabled, and the "Suspected duplicate group · pending confirmation" manual confirmation card is removed. The Reporter merges findings or keeps them separate directly based on root-cause evidence, and the `complete_finding_case_review` acceptance verdict is narrowed to `merged` / `independent`. The Findings page and the "Findings" tab of task details offer a one-click "AI auto-merge" entry point, and `POST /api/exploration/finding-case-review` can queue automatic batched review by filter/task without manually passing `finding_ids`.
- Screenshot- and evidence-related settings are on by default, and Playwright MCP screenshots inside the container are fixed (#188): unless explicitly saved, browser screenshots, screenshot timestamps, automatic traffic binding by the Agent, and automatic task intelligence recording are enabled by default (a value the user switched off manually is kept). `--browser chromium` is added automatically, the browser install version is aligned with the Dockerfile, a local `playwright-mcp` is preferred when invoked directly, and the working directory of stdio MCP servers is aligned with the current session/task directory.
- Manual notes and editing for findings (#198): `PATCH /api/exploration/findings/{id}` now supports editing the title, category, severity, status, summary, evidence, report, and notes. The finding detail page gets a notes card and an edit dialog, the findings list and the task Findings tab show a notes preview, and notes are included in full-text search, task archives, and Markdown/CSV/JSON exports.
- Closed or paused tasks can be resumed in place and steered further (#196): new orchestration tools `resume_task`, `set_task_goals`, and `add_task_intent`, plus `POST /api/tasks/{id}/resume` (including MCP `resume_task`). Paused tasks can be resumed, and tasks in a terminal state can be reactivated by appending goals/intents, while keeping the original task graph, findings, and asset context.

### Fixed

- Limit memory usage of the ARTEX container and tools (#194): the Compose default sets 4 GiB of memory, disables container swap, and allows 512 processes/threads (overridable via `.env`). Foreground/background Bash, custom commands, and Python scripts all go through tool resource protection (default 2048 MiB / 120s). On Linux this can be delegated to kernel limits under cgroup v2; in ordinary containers it falls back to process-tree sampling. `/api/system/metrics` now includes container and tool limit information.
- Fix performance problems in the intercept approval list caused by polling the full history and running `COUNT(*)` over the whole table (#186): added a partial covering index and a lightweight endpoint `GET /api/intercept/pending/summary`. Pagination over large tables uses catalog-based approximate estimates or bounded counts, and the frontend consistently uses lightweight polling that pauses on hidden tabs and prevents re-entry.
- Fix OpenCode Go usage-window exhaustion not triggering multi-account rotation (#184): added the `GoUsageLimitError`, `usage limit reached`, and `usage_limit_reached` markers to quota-exhaustion detection.
- Fix task archive packaging aborting with an error on non-regular files such as Unix domain sockets (#199): the packaging stage skips special entries that are neither directories nor regular files and logs their paths.

## [0.3.31] - 2026-11-23

### Added and Improved

- One-click backup and migration (#160): from System Configuration you can download a single backup file containing the database, task workspaces, sessions, traffic, evidence, archive packages, MITM certificates, and skills, and upload it to restore on another instance. Restore validates the backup first and then replaces everything as a whole on restart. If replacing the database fails, the original data is kept; if the process is interrupted, file replacement is completed on the next start.
- Native Google Gemini API (`gemini`) protocol support (#170): connect directly to Google AI Studio or a natively compatible gateway, with streaming and non-streaming calls, automatic Base URL normalization, and model list fetching. Matching configuration notes were added to the settings page and type definitions.
- One-click cleanup of historical findings on the Findings page (#157): via `DELETE /api/exploration/findings`, atomically delete findings by scope ("all / current filter / selected"), together with their source exploration nodes, retest records, and merge relations. If an affected task is archived or being soft-deleted, the request is blocked automatically with 409.
- Hot-update the Worker concurrency of running tasks (#171): task details can set 0 (follow global) or 1–50. Changes to global work concurrency and the Worker pool are propagated to tasks that follow the global setting. Scaling up starts Workers immediately; scaling down waits for the current intent to finish before exiting, so in-progress work is not interrupted. Details show the actual number of live Workers and the target number. The setting is persisted and reused when resuming after a restart.
- `PATCH /api/tasks/{id}` gains `worker_count`. Task endpoints return `worker_actual_count` (live pool loops, including Workers waiting to exit during scale-down) and `worker_target_count` (effective target), distinct from `in_flight` (number of intents being executed).
- Updated the README with the ChainReactors branding, notes on the upstream `Autumn-27/ARTEX` fork, and notices about commercial licensing and the contributor agreement.

### Fixed

- Fix running tasks still using the old Worker pool model configuration (#141): saving a new profile binding now replaces the runtime Workers even when the concurrency and slot names are unchanged. Idle Workers whose old configuration is no longer valid exit immediately; Workers that are executing switch over after finishing their current intent, and new intents are no longer picked up under the old binding. The task model chain does not override explicit Worker pool bindings, and historical blocked intents are not re-run automatically.
- Fix the request Repeater re-parsing the original request target and normalizing the URL (#163): the frontend and backend now split scheme/authority from the raw request-target, so special characters in the query string are not percent-encoded automatically and `../` path segments are not collapsed.

## [0.3.30] - 2026-11-14

### Added and Improved

- New MCP server: external agents can use `/mcp` (Streamable HTTP) to view tasks and findings, create tasks, pause/resume tasks, and add hints. Access tokens support permission scopes, company restrictions, task quotas, expiry, and revocation, plus call auditing, source IP/CIDR allowlists, and trusted proxy configuration. Disabled by default. The endpoint authenticates with its own access tokens, not HTTP Basic Auth.
- Unified outbound HTTP request identity: Go requests and the two Python harvesting templates pick a User-Agent at random from 20 standard desktop browser User-Agents. Environment variable and explicit header overrides are preserved, and redirects and retries of the same request reuse the chosen value. This change only affects HTTP request headers.

### Fixed

- Command interception now matches not only the raw tool input JSON but also decoded nested string values, fixing dangerous commands slipping through because of newlines, tabs, and escaped quotes. Rules on raw JSON and the behavior for non-JSON input are preserved.
- Upgraded `go-mitmproxy` v1.9.2 → v1.9.5, fixing a nil-pointer panic when the upstream SOCKS5 handshake fails; failures now return 502 and correctly trigger the proxy failure callback.
- Fixed the copy command for frontend build output in the README so it avoids nested directories and creates the target directory.

## [0.3.29] - 2026-11-11

### Added and Improved

- Optional "no-result stop-loss": a one-time check based on actual running time, number of distinct findings, and minimum severity. If the thresholds are not met, the task wraps up automatically and shows "Stopped: no results". Time spent paused, queued, or outside the schedule window is not counted, and the clock restarts after a revival. Off by default. The stopped state reuses `timeout`, so existing `on_task_timeout` triggers still run and may consume tokens.
- Task details gain a read-only file browser with directory navigation, recent files, text and image preview, single-file download, and directory ZIP download. Intent directories show the corresponding title and status, and the UI is available in Chinese and English.

### Fixed

- The no-result check is serialized with finding writes, and the number of distinct findings is recomputed in the same transaction, so a task that reaches the result requirement at the critical moment is not stopped by mistake.
- When a side-question summary is empty, truncated, or too long, it is retried once automatically, and failure reasons are broken down in more detail. Failed summaries are not cached, and the retry counts toward the existing call count, usage, and timeout limits.

## [0.3.28] - 2026-11-10

### Added and Improved

- English UI and language switching, covering tasks, approvals, settings, notifications, scheduled tasks, and other pages, with consistent translations for common statuses, dates, and error messages.
- The traffic page shows full traffic IDs, supports searching by ID, and copying in HTTP contexts; the Agent can use the ID directly to read existing traffic.
- Finding statistics and lists use the same filter conditions and distinguish between distinct findings and the number of raw reports.

### Fixed

- When the Basic Auth session expires, authentication is restored in the current tab, preventing background requests from repeatedly popping up the browser auth dialog, while keeping the application login state.
- Fixed English UI preview, coverage graph lifecycle, and runtime errors on some pages, and added translatable error codes for authentication, outbound probing, and other errors.

## [0.3.18] - 2026-10-12

### Approval Review

- Script review snapshots: the review model is given the path, size, SHA-256, and source code of directly referenced scripts; if the snapshot is incomplete, the request is forced to manual approval.
- Approval side-question sessions: ask follow-up questions continuously based on the approval context. The side model cannot run tools or change the approval state.
- Full-text search over approval records, exact lookup by approval number, date range filtering, and combined filtering by status and decision source.
- Fixed clipping of the script area in approval details, the display of script expand state, and the chat layout after closing the side panel.

## [0.3.17] - 2026-10-10

### Scheduled Tasks

- Calendar-style scheduled tasks: create, edit, enable/disable, and delete tasks based on time rules.
- The task list shows schedule status and next run time, and a scheduled task management page was added.
- Filter scheduled tasks by date range, a calendar-style run timeline, and bulk selection operations.
- Improved the display of run-now, pause source, and status colors, and the timeline is refreshed after schedule status changes.

## [0.3.16] - 2026-10-09

### Access Control

- Optional HTTP Basic Auth access control, configurable in System Settings; also fixed configuration persistence holding the request lock.

### Merging Duplicate Reports of the Same Vulnerability

- After generating an individual report, the Reporter uses candidate evidence from the same task to decide whether it is the same underlying defect: clear duplicates are merged, and when evidence is insufficient a suggestion is submitted for manual confirmation.
- Expandable finding folders, a unified report, the original severity distribution, distinct finding / raw report statistics, and merge history. Every original report, its evidence, and its traffic are kept.
- Manually organize selected historical records, remove members, and prevent automatic re-merging; inherited tasks stay read-only.
- The unified report uses evidence version checks. Exports default to the unified report and can include the original sub-reports; if it has not been generated or is stale, this is stated clearly and the original material is kept.

## [0.3.15] - 2026-10-07

### Deployment and Release Maintenance

- Migrated to the standalone `RuoJi6/ARTEX` repository, keeping the original commit history and branches.
- The in-page online update source is `RuoJi6/ARTEX`; GitHub Actions builds packages for five platforms plus SHA256 checksum files.
- Docker Hub images are built on native AMD64 and ARM64 runners, and program startup, database connectivity, and the embedded frontend are verified.
- After both architectures pass verification, the `v0.3.15` and `latest` images and the corresponding packages are published.
- Compose and the deployment instructions use this repository's images, with added migration steps for keeping data in existing deployments.

### Interception

#### New Features

- **New built-in interception rule "delete-style endpoint paths"**: the previous built-in destructive HTTP rule only recognized the DELETE **method**, but most applications' delete endpoints can be triggered with GET/POST, and a call such as `curl 'http://t/api/user/delete?id=1'` will really delete data on the target. A `deny` rule now covers `/delete /del /remove /unlink /erase /destroy` (the verb must be followed by a separator, so `/delivery`, `/details`, and `/delta` are not blocked by mistake). Existing instances get it after upgrading; it can be disabled or deleted under "System → Command Interception".
- **Token consumption of model fallback approval can be viewed separately**: approval calls previously had no separate metering attribution, so their cost could only be guessed. They are now metered separately, and a usage card appears under the "Model fallback approval" switch in "System → Command Interception": cumulative totals for calls, input, output, cache reads, and cache writes, plus a mini bar chart of daily consumption for the last 30 days.

### Finding Notifications

#### New Features

- **Push findings to IM**: a new "System → Notifications" page can push scan findings to six channels: **DingTalk, Feishu (Lark), WeCom, generic Webhook, Telegram, and email**. Each type can have any number of instances, and each instance has its own enable/disable, rate limit, and filter rules.
- **Two push timing modes, real-time and digest**: real-time mode sends each match immediately; digest mode merges them into a single message per global period (default 30 minutes), starting with the number of new findings and their severity distribution. For "critical in real time, everything else as a digest", create two channels and configure them separately.
- **Filter rules support four dimensions**: minimum severity, restricting to specific tasks / asset scopes, include and exclude keywords for finding type (exclude wins), and whether to receive disposition status changes (off by default). Messages include a "View details" button whose target is set by the global "Backlink URL"; if left empty, no button is added.
- **Delivery history and manual resend**: lists each delivery's status, attempt count, failure reason, and channel, filterable by channel and status; failed items can be resent with one click (resending resets the retry count).
- **Masked display of channel credentials**: webhook URLs, signing secrets, bot tokens, SMTP passwords, and so on are only shown as masked values with a trailing-character hint. Submitting the masked value unchanged means "do not modify", and clearing the input deletes the field.

#### Fixed Issues

> This section is the result of a security audit performed after the first version of the feature was finished. Each item was reproduced first, then fixed, then covered by a regression test.

- **Fix masking bypass via "change the target URL, keep the credentials" (critical)**: config merging always kept the stored value for "keys not mentioned", so by changing only the URL and staying silent about the credentials, one could make the server send the real stored credentials to an arbitrary address, completely silently. Now, whenever the target URL changes, every credential field must be stated explicitly: either a new value, or explicitly empty to indicate it is no longer needed.
- **Fix zero escaping of untrusted content in markdown-based channels**: finding titles and summaries come from model output and asset URLs from scan results, so a crafted title would render as a clickable external link in DingTalk / WeCom / Feishu, and image syntax would be fetched by the client at render time, leaking the reader's IP. Content is now consistently collapsed to a single line and markdown metacharacters are escaped, and the escaping happens at each channel's rendering output rather than in the shared title function.
- **Fix SSRF surface of delivery URLs**: loopback, internal network, and cloud metadata addresses were all deliverable, and the first 200 bytes of a failed response body went into `last_error` and were echoed back in delivery history, forming a semi-blind read primitive. Protection now happens at **dial time**, covering DNS rebinding, and cross-host redirects are rejected. Loopback and link-local addresses require explicitly setting `ARTEX_NOTIFY_ALLOW_LOCAL=1`; RFC1918 private networks are still allowed (self-hosted internal SMTP relays are common).
- **Fix push credentials leaking through error messages**: DingTalk's `access_token`, WeCom's `key`, and Telegram's bot token all live in the URL, and on delivery failure the full URL flowed into four places: `last_error`, delivery history, server logs, and frontend messages. It is now consistently redacted, keeping only `scheme://host` and the underlying cause.
- **Fix silent loss when a truncated digest message marked the whole batch as delivered**: the truncated findings were neither in the message nor in the failure list, yet delivery history showed success. Packing is now done by **whole entries**, only the ones that fit into this message are marked, and the rest go back to the queue for the next message without consuming retry attempts; the message header also states how many more will follow in the next message.
- **Fix a typo in the minimum severity threshold silently disabling the filter**: when `min_severity` was mistyped as something like `hgih`, the unknown severity had ordinal 0 and the check degenerated to always-true, so users who thought they only received critical findings had every finding pushed into their group. Values are now validated on the write path, and the valid options are listed.
- **Fix `rate_per_min = 0` (no rate limit) being unreachable**: the DB write layer silently changed an explicit 0 to the default value, so operators thought they had lifted the rate limit while it was still in effect. The default is now filled in at the API layer when the field is absent.
- **Fix digest channels completely bypassing the token bucket**: `rate_per_min` previously had no effect in digest mode. The number of entries claimed is now constrained by both the quota for the current round and an in-memory upper bound.
- **Fix failure handling judged by the maximum attempt count of the whole batch, making old deliveries drag down new ones**: an old delivery that had already been retried twice would drag brand-new deliveries in the same batch into failed, and new findings were lost permanently without a single retry. This is now decided per entry.
- **Fix deliveries in a digest batch whose snapshot could not be parsed being silently marked as successful**: such entries were skipped at render time but counted as successful along with the rest of the batch. They are now explicitly marked as failed with a reason.
- **Fix the number of deliveries per channel per round possibly exceeding the lease duration**: in multi-instance deployments, rows whose lease had expired would be claimed again, sent twice, and have their attempt count incremented twice. The per-round cap is now derived from "lease / per-attempt timeout", and an assertion pins the relationship between these constants.
- **Fix Telegram truncation possibly cutting HTML entities**: truncation only avoided half tags, not entity fragments such as `&amp`, and the parser might reject the **entire** message because of it. Both are now avoided.
- **Fix the email channel treating temporary SMTP failures as permanent**: 4xx responses such as greylisting `450` are temporary rejections that should be retried later, but were previously all treated as fatal, so servers with greylisting enabled caused every push to fail after the first attempt. They are now distinguished by the first digit of the reply code: 4xx is retryable, 5xx is a permanent failure.
- **Fix submitting nested structures actually storing the mask literal in the database**: object fields such as `webhook.headers` can only be masked or submitted as a whole; putting the mask sentinel inside the object caused it to be stored as a real value, silently breaking authentication. Such submissions are now explicitly rejected.

#### Design Notes

- **The finding-write transaction only does one blind INSERT**: `notification_events` is written in the same transaction as the finding, so commit guarantees both are atomically consistent. This INSERT deliberately does not read the channel table or run the user's filter rules, and it is wrapped in a `SAVEPOINT`; otherwise one misconfigured filter condition could abort the transaction and keep a critical finding from being stored.
- **Deliveries are claimed with leases rather than long transactions**: after claiming with `FOR UPDATE SKIP LOCKED`, the row is set to `sending` and `next_attempt_at` is pushed into the future as a lease, so no database lock is held during delivery. Rows left behind by a crashed process are claimed again after the lease expires, self-healing without infinite retries.
- **Rate limiting does not consume the retry budget**: the quota for the round is computed from the token bucket first, and then that many entries are claimed. The reverse order would charge an attempt to deliveries held back by rate limiting, and the three-attempt budget would be exhausted by waiting alone, ending in failure.

### Test Infrastructure

#### Fixed Issues

- **Fix assets left behind permanently because of cleanup ordering in the company ICP attribution test**: `defer d.Close()` runs when the function returns, before `t.Cleanup`, so all cleanup statements ran on an already-closed connection, the errors were discarded, and test assets and companies were left in the database permanently, which also made other tests that assert on asset counts fail mysteriously. Closing the connection now also goes through `t.Cleanup` and is registered first, and cleanup failures are surfaced.

### Traffic

#### New Features

- **The traffic list supports content search, path / status code / length filters, and column sorting**: the filter row can filter by **response content** (using the full-text index), **path**, **status code** (exact value or a bucket such as `2xx`), and **response length range**. The table header can sort by time, status code, and response length, and the sort preference is stored locally. Two new indexes take effect automatically after existing instances upgrade; the Agent tool's query contract is unchanged.
- **"Clear all" for the traffic list**: deletes all traffic records at once (ignoring the current filter), cleans up historical host directories no longer recorded in the index, then performs a full compaction and reports how much space was actually freed. Traffic evidence already bound to findings lives in a separate evidence store and is not affected.

#### Fixed Issues

- **Fix disk space not being freed after deleting traffic**: the index database was created without `auto_vacuum`, so the file never shrank; the full-text index is also `contentless_delete`, so `DELETE` only writes tombstones without reclaiming the original postings. Deleting traffic actually made the index larger (measured: capturing 6MB of bodies → 16MB index, still 16MB after deleting everything). Newly created index databases now enable `auto_vacuum=incremental`, and after each deletion a background job merges the full-text index and runs incremental vacuum in chunks, gradually returning space to the system (the same scenario drops back to 104KB). The write lock is released between chunks, so traffic recording is not blocked.

> Upgrade note: `auto_vacuum` can only be set when the database is created, so **index databases of existing instances still use the old mode**, and incremental vacuum is a no-op on them (a one-line notice is printed at startup). After upgrading, tombstone growth on such databases has stopped, and the space already used can be reclaimed once with "Clear all"; that step converts the database to incremental vacuum mode, after which routine deletions take effect on their own.

### LLM

#### Fixed Issues

- **Fix custom session headers not applying on the "one-shot LLM call" path**: goal decomposition (round 0) and cold-node compaction are both one-shot calls without a transcript store, so there was no session id on the context and the gateway never saw the header. For endpoints such as opencode zen that return 400 when the header is missing, this showed up as "round 0 fails, but later planner rounds work fine". These two paths now explicitly attach a session id that is stable per exploration, which also lets token usage be attributed correctly to the corresponding exploration (previously it was not recorded at all).

### Tools

#### Fixed Issues

- **Fix output truncation not applying to MCP and custom tools, letting large results flood the context**: MCP tool results were previously not truncated at all, and HTTP custom tools, because they were passed an empty tool context, always used a hard-coded 6000 characters instead of the session's configured limit. Both paths now go through `actool.Capture`: truncated to the session's `MaxOutputChars` (default 30000), and when `ToolOutputDir` is configured the full output is spilled to disk, leaving only the leading fragment and a file pointer in the message.
- **Upgraded norma to v0.4.3**: the harness layer applies `CaptureOnce` uniformly, so no tool (including ones added in the future) can overflow the context because it forgot to hook up truncation.

### Deployment

#### Fixed Issues

- **Fix the activity stream not connecting behind a reverse proxy**: the SSE URL was unconditionally built as `${hostname}:8787`. In deployments reverse-proxied to 443, the page loaded from `https://domain/` while SSE was pointed at port 8787, which is not exposed publicly, so the activity stream kept reconnecting. This is now decided by `NODE_ENV`: production defaults to same-origin, and only `next dev` keeps `:8787` to bypass Next.js buffering of SSE; the `NEXT_PUBLIC_SSE_BASE` override is kept. The README now includes reverse proxy deployment notes.

### Findings

#### Fixed Issues

- **Fix no scrollbar when the asset list overflows in the "By asset" view**: the outer card only had a `max-height` without a definite height, so the scroll viewport's percentage height could not be resolved, and with many assets the list either overflowed the card or was cut off without being scrollable. The height cap is now applied directly to the asset tree's native scroll container and adapts to the window height.

### Database

#### Fixed Issues

- **Cap the connection pool**: by default `database/sql` does not limit how many connections the application itself can open, and when the pool has no idle connections it unconditionally opens new ones, all the way up to PostgreSQL's `max_connections` (default 100) before being rejected. It is now capped at 32, and excess queries wait for an idle connection, so under the same load things get slower instead of failing. If `max_connections` has been lowered, lower this accordingly.
- **Improve connection reuse**: the default `MaxIdleConns` is 2, so with concurrency above 2 connections are closed after use and the next request has to redo the TCP and PostgreSQL authentication handshakes. The idle cap is now raised to match the total cap, and a 30-minute connection lifetime and 5-minute idle eviction were added so the pool naturally replaces long-lived bad connections.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.14] - 2026-09-24

### Task List

#### New Features

- **New "Findings" column in the task list**: shows counts by severity tier, critical / high / medium / low; non-zero tiers are colored by severity, so you can see the scale and distribution of each task's findings at a glance.

#### Changed Features

- **Narrower "Description / Goal" columns**: overly long content is truncated with an ellipsis and the full text appears on hover, reducing how much horizontal space long text takes up in the list.

### Exploration Graph and Planning Situation Overview

#### Changed Features

- **Slimmed down the planning situation overview (graph_overview) and capped every list**: recent facts, finished intents, pending intents, cold-region digests, and confirmed finding details all switch to "latest window + count fallback", and anything not shown can be queried on demand. This substantially reduces the per-round LLM context size and prevents context bloat in long tasks (the cold region of linked task overviews is limited too).

#### Fixed Issues

- **Remove reverse duplicate edges between digest and finding in the exploration graph after cold nodes are folded**.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.13] - 2026-09-19

### Asset Blocking

#### New Features

- **New global asset blocking rules (blocklist)**: enter exact-match and fuzzy-match domains / IPs / URLs as well as CIDR ranges, with full create/read/update/delete and enable/disable of rules. The management page is under "System → Asset Blocking". By default, government (`.gov` / `.gov.cn`) and education (`.edu` / `.edu.cn`) sites are blocked with built-in fuzzy rules.
- **Asset blocking is wired into the execution chain**: before dispatching an intent (`add_intent`) or inserting assets (`insert_assets`), the Agent checks the target assets against the blocking rules. Blocked intents are not dispatched, blocked assets are not inserted, and the asset information and blocking reason are returned to the Agent.
- **New task-level block / allow (allowlist) rules**: independent of the global rules and only effective for this task, evaluated as "block first, then allow". A block match is forbidden; if no block rule matches but the task has allow rules and none of them match, the result is "not allowed to test"; if no allow rules are configured, the allowlist is not enabled. They can be entered when creating a task, or created, edited, deleted, and enabled/disabled in the task details "Overview".
- **Task templates support a preset category and task-level block/allow rules**: a template can store a task category and a set of task-level rules, which are carried into the new task form when the template is applied.

### Operation Review

#### Fixed Issues

- **Tightened the model judge's output protocol to reduce false approvals caused by truncation**: the verdict explanation (comment) limit was reduced from 500 Chinese characters to 120, and the model is required to "output only JSON, with no preamble or code fences". This prevents a verdict from being truncated by `MaxTokens`, failing to parse, and then being allowed through by the model failure policy (fail-open).

### Task Archiving

#### Fixed Issues

- **Skip symbolic links during archiving instead of failing the whole package**: the archive format only supports regular files and directories end to end, so any symbolic link in the working directory used to make the entire task archive fail. The symbolic link is now skipped and logged, and the remaining files are archived normally (links are not followed, and nothing outside the directory tree is included).

### Accounts and Compliance

#### New Features

- **New "Terms of Use and Disclaimer" dialog before login**: you must check the box to agree before you can log in.

### License and Dependencies

#### Changed Features

- **The project is released under the AGPL-3.0 open source license**, and the license and disclaimer sections of the README were improved.
- **Upgraded norma to v0.4.1**.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.12] - 2026-09-17

### Exploration Feed

#### New Features

- **New "Exploration Feed" on the task details page** (#144): presents the task's exploration nodes (origin/goal/intent/fact/finding/hint/digest) as a timeline stream, with type filters, keyword search, ascending/descending order, pagination, and auto-refresh. On the "newest first, first page" view it acts as a live position and refreshes every round; once you leave that position it only accumulates an unread count without disturbing what you are reading, and "N new entries · back to latest" returns you with one click. Entries are grouped by day, so even when paging through a long task you can tell "which day this happened".
- **Each feed row shows the node id** (#145), making it easier to cross-reference the exploration graph and locate a specific node.
- **Expanding a feed entry shows upstream/downstream nodes and anchored assets** (#147): expanding an entry shows the node's upstream (where it came from) and downstream (what it produced) relations; hovering a related entry pops up that node's card (type/status/source/time/summary/payload snippet). The assets anchored to the node are also listed (type label + recognizable text). The related data is delivered along with the feed page, so expanding does not trigger extra requests.
- **Feed search can filter by node id** (#150): in addition to "content / source", the search box now matches node ids; enter a plain number or the "#41" form shown in the UI to locate the exact node.

### Intent Management

#### New Features

- **Intent deletion supports "soft delete / hard delete" modes** (#149): intents that are pending, running, or paused can all be deleted; deletion requires a reason, and the mode is chosen in the confirmation dialog.
  - **Soft delete (default)**: the intent is set to "Deleted" and the reason is stored in a separate field; the intent node and all of its output and lineage are kept.
  - **Hard delete**: physically removes the intent, along with exclusive descendant nodes "supported only by it" (cascading along output / intent chains down to the leaves), so no orphaned data is left behind. The deleted intent's token metering is kept, archived under the original date. Shared nodes (still referenced by other intents), goals, and the task's root facts are always kept, and the hard-delete dialog shows the estimated number of nodes affected by the cascade.

  In both modes the planner is notified that "this intent was deleted by the user + reason" and replans accordingly.

### Operation Review

#### New Features

- **Approval records can be filtered by status and decision source** (#139): filter approval records by approval status and decision source to quickly find the record you want.

#### Fixed Issues

- **Pending approval requests are loaded independently of history pagination** (#133): pending requests are no longer affected by history list pagination and remain fully visible while paging through history.

### Agent

#### Changed Features

- **The Worker role description now uses generic cybersecurity-platform wording** (#138).

#### Fixed Issues

- **Fix cold-node compaction never triggering**: the Compactor is now wired into the per-task planner. Cold-node compaction (cold-digest) previously never ran because it was not wired in; it has been restored.

### Chat

#### New Features

- **Chat supports @ references to multiple record types with scroll pagination** (#135): you can @-reference several types of records in chat, and the reference candidates load with scroll pagination.

#### Fixed Issues

- **Long message bubbles are constrained to the conversation panel** (#137): overly long message bubbles no longer overflow the conversation area.
- **Fix "missing upload file" when uploading a file before a new conversation has been created**: the Composer's file picker now snapshots the `FileList` into an array before clearing the input and invoking the callback. Previously, in the draft state the conversation had to be created asynchronously first, and by the time execution resumed, the `FileList` that is live-bound to the input had already been cleared, so the upload lacked the file field and the backend returned 400.

### Traffic

#### Fixed Issues

- **The traffic recording proxy listens only on 127.0.0.1 by default** (#129, #130): prevents the default configuration from exposing an open proxy on other network interfaces.

### Web

#### Fixed Issues

- **Fix the global header missing from the task list page in the static export build**.
- **Add the missing related-traffic mock for the demo finding detail page, fixing a blank screen**.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@RuoJi6](https://github.com/RuoJi6)
- [@dingpotian](https://github.com/dingpotian)

## [0.3.11] - 2026-09-15

### Operation Review

#### New Features

- **Approval records support source navigation** (#125): clicking "Source" on an approval record jumps back to the tool execution that triggered that approval: it opens the original full session, automatically pages to the target position, expands the command and result in place, and centers and highlights it in the scroll area while keeping surrounding messages readable; automatic correction stops when the user scrolls manually. Across ordinary conversations, task Workers, planners, and main Agent segmented sessions, the target is located precisely via the persisted `tool_use_id` and task mapping (with a new scoped call-ID index). When the target is missing, duplicated, or ambiguous, an explicit message is shown instead of jumping to some other execution. A clear message is also shown when the session was deleted or the task was archived / the record is missing.
- **Approval records support paging** (#115).

#### Changed Features

- **Slimmed-down model review input** (#124, #125): the input to model review (the LLM judge used when no rule matches) is narrowed to a versioned JSON of "this one complete tool call + explicitly selected short background + the local working directory". The background only takes real user messages (the current user message of a chat / task main Agent). Workers no longer attach an intent summary, and background inherited from a parent Agent is cleared; planners and auto-triggered sessions do not fabricate user messages. Task description, goals, operating constraints, the global exploration situation, call history, and the Worker's full intent are no longer attached; these are still used as before for Agent execution and independent session auditing, they just do not go into operation review. All verdicts must output JSON `decision`/`comment`, and the explanation must include "the actual operation, the consequences if it succeeds, and the rule matched"; instructions inside arguments or background cannot change the review policy. The input snapshot actually sent to the model is saved along with its fingerprint; old snapshots are kept and labeled with their version, and old inputs are not reconstructed from current data.

#### Fixed Issues

- **Model verdicts wrapped in code fences are no longer silently allowed** (#126): if the verdict JSON returned by the model was wrapped in a ``` code fence, parsing used to fail and the request was silently allowed via the model failure policy. The fences are now stripped before parsing, and the configured failure policy is applied only if parsing still fails.

### Agent

#### New Features

- **Experimental noa context compaction** (norma upgraded to v0.4.0): an experimental feature that can be enabled in System Settings, off by default. When enabled, noa (model-driven context compaction) takes over context compaction for the four Agent types (main Agent, planner, Worker, and chat), replacing built-in compaction. The compacted originals are archived persistently and centralized under `<workDir>/noa/<session ID>/` (not scattered across task directories), with one globally unique directory per session ID. If integration fails it automatically falls back to built-in compaction without interrupting real tasks. The switch is read once per run, so toggling it only affects runs started afterwards.

#### Fixed Issues

- **Exploration graph tools reject calls without a task context instead of crashing on nil**: calling exploration graph tools outside a task context now returns a clear error instead of crashing on a nil store dereference.

### MCP

#### New Features

- **Support for legacy SSE MCP servers** (#117): compatible with MCP servers that only provide the old-style SSE transport.

### Traffic

#### Fixed Issues

- **Traffic search matches recorded hosts in a port-aware way** (#114): host matching in `traffic_search` now takes the port into account, so records for the same host on different ports no longer bleed into each other.
- **An error migrating the `traffic_search` description no longer interrupts subsequent reporter migrations**: a single migration failure is isolated and does not affect the migrations that follow.

### Web

#### Changed Features

- **Dividers between finding options in task retest** (#122): separators between the finding options to retest make it visually clearer.

#### Fixed Issues

- **Fix the whole demo task details page crashing**: in mock mode the "Sessions" tab of task details fetches `GET /api/tasks/<id>/side-questions` (side-question history), but the mock handler had no such route, so the read fallback returned `[]` under the rule "a path ending in s is a collection". As a result `data.items` was `undefined`, and the side hook's `merge()` threw `TypeError: t is not iterable` when iterating over it. The exception happened inside the `setItems` updater, so React deferred and rethrew it during render, the caller's `catch` could not catch it, and the whole page was taken over by the error boundary showing "This page couldn't load". The mock handler now explicitly returns an empty side-question history, and `sideAPI.history` also normalizes its return value (any non-array `items` becomes `[]`) as defense in depth.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@RuoJi6](https://github.com/RuoJi6)

## [0.3.10] - 2026-09-13

### Network

#### New Features

- **Web search gains the official DeepSeek source**: it reuses the currently active LLM configuration directly. It differs in nature from the other three sources: DeepSeek has no search API that can be called directly; search exists only inside its Anthropic-compatible API (the `web_search_20250305` server-side tool) and is executed by DeepSeek's servers. Therefore it **only supports the official DeepSeek endpoint + the anthropic protocol** (OpenAI-protocol endpoints reject server-side tools outright), each search **costs an extra model call**, requests **do not go through the search egress proxy**, they **are not recorded in traffic logs**, and results **contain only titles and links** (no snippets; use WebFetch when you need the page body). The settings page explains these limitations but **does not validate or block**; it is up to the user to confirm the requirements are met, and the "Test search" button runs a real query to verify.

### Agent

#### New Features

- **Workers can look back across works**: new `search_all_worker_traces` (search matching steps globally by keyword across the execution traces of every work in this task, without knowing the intent_id first) and `get_worker_trace` (after locking onto a work, list its step stream, search in place by keyword, and fetch full content by step_id). These let a worker reuse observations other works saw but did not write into facts, avoiding duplicated effort.
- **`node_detail` is made available to workers**: together with the look-back tools above, once a worker has an intent_id / node id it can query that node's full details directly.
- **Planning rounds triggered by `add_hint` are announced explicitly**: previously a new hint was just folded into the situation overview for the planner to discover on its own. Now an `add_hint` records a trigger for the planner saying "a human added N strategic hints: ..." (a batch counts as one, not one message per hint), so the planner is told explicitly that "this round was triggered by new hints" and sees the hint content directly.

#### Changed Features

- **The global situation prompt now uses a "loosened" tone**: it encourages divergent exploration and timely reporting of cross-intent leads rather than converging too early.
- **Streamlined worker boundary wording**: a first obstacle does not mean the avenue is exhausted; the focus is "work through the bypass techniques within this intent before drawing a conclusion".
- `insert_assets` drops the per-asset `related` parameter: its only effect was to decide whether the asset would be added to this task's scope, and the value was not stored (it became void as soon as the same asset was registered again, and the UI did not show which assets had been judged unrelated), so in practice it just made the model make one more judgment that was not retained.
- **The test scope (`task_scope`) is no longer affected by the asset coverage switch**: the automatic scope inclusion of `insert_assets` (`source='auto'`) runs whether coverage is enabled or not, and `add_task_scope` is always provided to the planner / in-task main Agent / goal decomposition Agent. The scope is the task's authorization boundary and the filtering basis for asset queries; the coverage switch only decides whether it is used as the denominator for metrics, not whether the scope itself accumulates. Previously, turning off coverage disabled both the `auto` and `agent` write paths, leaving `task_scope` with only rows added manually in the UI. `list_untested_assets` is still hidden when coverage is off (it is purely a coverage view).

#### Fixed Issues

- **Fix assets leaking between tasks** (#59): `list_assets` previously hard-coded the task id to 0 and queried the entire shared asset store unfiltered, and the model had no way to express a scope filter, so it treated other tasks' assets (especially IPs) as targets of this task and the testing direction was led astray. It now only returns assets that fall within the test scope (`task_scope`) of **this task and its directly linked tasks**, matched by **ownership** rather than literal value: if the scope contains a root domain, all subdomains/services/endpoints under it can be found; if it contains a network range, hosts and services within that range can be found. Fetching an out-of-scope asset directly by id also returns nothing. Non-task contexts (Auto/pentest) have no scope to go by and still fall back to the whole store. This also fixes an ownership blind spot where IP-addressed hosts (such as `http://1.2.3.4/api`) could not be matched by a network range scope. The "Test assets" view in the UI (filtered by task producer) is not affected.
- **Fix the worker cross-work look-back tools being removed by mistake**: after `search_all_worker_traces` / `get_worker_trace` (and `node_detail`) were added to the worker default tool set, an old migration that "narrowed the worker tool surface" unbound them again at startup, so workers never actually got these tools. They have been removed from that unbind list, and databases that had already run the old migration get them re-bound to the worker once.
- **Fix occasional storage failures for `/btw` side questions**: the side_question checkpoint now strips NUL (`\u0000`) escapes, which JSONB does not support, before being stored, avoiding write errors for content containing that character.

### Triggers

#### Fixed Issues

- **Merged trigger sessions deduplicate task descriptions/goals by task**: when multiple tasks are triggered together, the description/goals of the same task are no longer concatenated into the message repeatedly, preventing long goals from piling up and blowing up the context.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.9] - 2026-09-11

### Agent

#### New Features

- The in-task main Agent supports **multiple sessions**: create, switch, and independently reset context; every session is interactive.
- Persistent `/btw` **side questions**: ask follow-ups without interrupting the main line; questions and answers are stored and survive restarts.
- `spawn_task` gains `source_task_ids`, so a new task can **inherit read-only** the assets and findings of its source tasks.

#### Changed Features

- Disabled workers' cross-engagement memory and narrowed their default tool surface: reading context and cross-work review are planning responsibilities; a worker only handles executing and writing back a single intent.
- Streamlined the worker default prompt; `get_worker_output` drops the `terminated` and `worker_name` fields; streamlined the descriptions of `insert_assets` / `list_assets`.

#### Fixed Issues

- Fix works being cut short by **idle turns**: the model sometimes spends an entire turn only outputting thinking, with neither text nor tool calls. The harness sees this as a natural end (`end_turn` with no `tool_use`) and wraps up with `completed` + an empty summary, so an unfinished intent stops halfway, showing up as "the task ended normally but there is no written summary". None of the five LLM retry layers can catch it: it is not an error; the entry point for same-provider safe-window retry is "stream failure"; the circuit breaker treats `err == nil` as success; intent re-run only recognizes `model_error`. The SDK's empty-response retry cannot catch it either, because that layer decides emptiness by "whether any event was yielded", and thinking deltas are themselves events. The work's Stop hook now recognizes such turns and injects a continue instruction so the model carries on to the next step with the thinking it has already produced. "Resend as-is" was deliberately not chosen, because this kind of idling is usually determined by the shape of the prompt and context; it is stable behavior rather than random flakiness, and resending would just make the model think it through again.
- The count reuses the **empty-response retry count** from "Retry & Backoff" on the LLM page (both address "the model finished but produced nothing substantive", just with different criteria and means). Default 2; set `-1` to turn it off and revert to the old "idle means wrap up" behavior. It is a **total** cap per intent, not a consecutive count: the harness itself already limits consecutive idling to a single nudge, and the allowance is only refreshed after a real tool turn has happened, so this number guards against loops like "tool → idle → nudge → tool → idle" exhausting the intent's budget. When triggered, the log records `[work <worker> · #<intent>] idle turn ... injecting continue instruction (n/N)`. See §1.1 of the design doc `docs/llm-retry-design.md`.
- Fixed the context budget and input layout of `/btw` in long conversations; in non-secure contexts (non-HTTPS access) side request IDs are generated with a fallback.

### Traffic

#### New Features

- Findings can **link multiple pieces of traffic evidence**, which can be ordered, annotated, and distinguished by role (request/response/supporting).
- The report Agent **automatically links** relevant traffic evidence before writing a report.
- New Agent **traffic binding switch**, and evidence handoff between Agents was completed.

### Tasks

#### New Features

- **Session-level finding retest**: retests run in a separate Agent session, and the list and details show the running status.

### Interception

#### New Features

- Approval records gain **details and execution audit**: view the tool request context, the model/rule preliminary decision, execution output, and argument fingerprint.

### Assets

#### New Features

- Task test assets support **DSL search**.

### LLM

#### Fixed Issues

- Fix connection tests not sending the custom session header, which made opencode zen return 400.

### Network

#### New Features

- The HTTP transport of MCP supports **skipping TLS certificate verification**, making it easier to connect to services with self-signed certificates.

### UI

#### New Features

- The session list is grouped by Agent, with expand/collapse and independent pinning; conversations can be filtered by Agent.
- The attack path graph renders digest nodes and collapses their members.

#### Fixed Issues

- Fix a blank screen caused by out-of-sync login credentials.
- Interception messages now clearly say "platform control" so they are not misread as a defense on the target side.

### Deployment and Updates

#### New Features

- **One-click in-page updates**: the System Configuration page gains a "Version & Updates" card, and the top bar shows a notice when a new version is available. The flow is: download the release package → verify `SHA256SUMS` → smoke test → stage → exit and let the supervisor script relaunch to complete the swap; the page refreshes automatically.
- New supervisor launch scripts `start.sh` / `start.bat` as the official entry point (included in both the release packages and the Docker image; `install.sh` is unchanged). They decide whether to relaunch based on the exit code and forward SIGTERM to artex. All verification and swap logic lives in Go, so the scripts stay dead simple.
- Automatic safety net on failure: if verification or the smoke test fails, the new version is discarded and the current version keeps running; if the new version fails to start 3 times in a row, it rolls back to the previous version. The settings page also offers a manual rollback (note that the database schema is not rolled back).
- Updates only trust GitHub domains and require HTTPS; the release source is not configurable, and one-click updates are disabled for development builds. GitHub query results are cached for 30 minutes so the top-bar notice does not exhaust the API quota.

#### Known Limitations

- Under Docker only the program is swapped, not the image: the toolchain is not upgraded along with it, and recreating the container reverts to the version bundled in the image; when needed, still use `docker compose pull artex`.
- `skills/` from the release package is not synchronized, so built-in skills added in a new version do not take effect automatically.
- Updating means restarting, which interrupts running tasks.

### Dependencies

#### Changed Features

- Upgraded norma to v0.3.7.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@RuoJi6](https://github.com/RuoJi6)

## [0.3.8] - 2026-09-09

### LLM

#### New Features

- New "Retry & Backoff" tab on the LLM page: both the **count** and the **interval** of all five retry layers are configurable. A failed model call passes, from inner to outer, through connection retry (SDK: connection reset / timeout / 429 / 5xx before the stream starts), empty-response retry (SDK: finished normally without any content, openai format only), same-provider safe-window retry (replaying a broken stream before any output has been delivered to the caller), round-robin circuit breaking (cool down and skip after consecutive failures reach a threshold), and intent re-run (re-run the whole intent after a worker ends with model_error). An outer layer only kicks in once the inner one is exhausted. Each layer has two knobs with uniform semantics: empty = use the original default count and exponential backoff; a count = use that count; an interval = replace exponential backoff with a fixed interval; -1 = turn off this retry layer. The first three layers follow the endpoint and can override the global defaults field by field in each model configuration (pinning only the interval still inherits the global count); circuit breaking and intent re-run have process-level semantics and have only one global setting. Changes take effect immediately after saving, no restart needed. Leaving everything empty gives the current behavior, and old databases are byte-for-byte unchanged after upgrading (new columns default to 0, and a missing settings key means all defaults). The connection test deliberately does not use these parameters: it has a 30s hard timeout, and stacking user-configured retries on top would only make working endpoints fail the test with a timeout. See the design doc `docs/llm-retry-design.md`.
- Each LLM configuration supports a custom **session header** (`session_header_key`): when non-empty, every LLM request carries that HTTP header, whose value is the session id of the current run (`conv-<id>` for chat sessions, `exp<x>-worker-i<intent>` for workers, and so on). This is for gateways that do prompt caching / sticky routing based on a session-id header. It is implemented by reading the session id from the request context and injecting it, so norma does not need changes and the same shared provider can send different header values per session. Old databases get a migration, and the frontend LLM configuration dialog gains an input field.

#### Fixed Issues

- Fix saving an LLM configuration failing with `23502` when the session header field is empty: the column is `NOT NULL DEFAULT ''`, but `NULLIF($n,'')` was applied by mistake, writing an unset session header as NULL and violating the not-null constraint. The value is now passed directly with empty-string semantics.

### Agent

#### New Features

- Wall-clock timeouts now **wrap up in place**: relying on norma v0.3.6, when `MaxDuration` is reached the running tool is interrupted and the run continues on the live ctx for the wrap-up rounds (writing back what has been identified + a summary, with terminal state timeout). It no longer relies on the worker/planner's own external hard ctx of `maxDur+90s` killing a stuck run as `aborted_tools`. Chat uses the same harness and automatically gets the same behavior; mainagent has no `MaxDuration` and is not affected.
- Stall safety net: when the planner wakes up on a heartbeat / no-change wakeup and the whole graph has no open or running intents, the opening message becomes a stall alert, stating clearly that no worker is running and no direction is queued, and that this round must produce one or more distinct new intents (producing 0 intents is not allowed).

#### Changed Features

- Restructured the worker prompt: the intent / launch instruction / raw JSON of anchored assets moved into the system prompt, which is rebuilt every round and never compacted away, and continuation no longer depends on the first transcript message surviving. The initial user message is slimmed down to just the global situation overview (degradable, tolerates staleness). The cost is that the system prompt now mixes in per-intent data and loses cross-intent cache reuse, a deliberate trade-off to "never lose the intent".
- Streamlined the default planner / worker bodies and fixed several issues seen in practice: the planner now distinguishes `recent_done` by state (for blocked/exhausted, check the trace before deciding; treat them neither as dead ends nor as things to blindly re-run); negative conclusions become "observation / doubtful, not definitive" and evidence must be examined before accepting them; if the goal is not met and there are no open/running intents, intents must be produced (hard floor); depth takes precedence over coverage. Workers write negative conclusions only as "observation + tentative reading", with the verdict left to the planner; cross-intent leads go into the fact summary for the planner rather than being chased by the worker itself. Reseeding appends the new default as a new version and switches to it; user customizations / old versions stay in history and can be rolled back.
- Narrowed the work agent's default tool set and asset write-back guidance: a worker is only responsible for executing and writing back a single intent, while reading context / cross-work review are planning responsibilities, so `list_facts` / `node_detail` / `list_companies` and cross-work search (`search_all_worker_traces` / `list_worker_traces` / `get_worker_trace`) were removed from its defaults, leaving only `list_findings` (dedupe before reporting a finding) + `add_finding` / `record_fact` + `insert_assets` / `list_assets`. Stale field descriptions in the prompt that conflicted with the `insert_assets` schema (`type=tech`/`on_url`/`props`) were removed. Old databases get a one-time migration that strips the corresponding bindings; bindings of the same name for planner/main are untouched.

### Exploration Graph

#### New Features

- **Exploration graph cold-node compaction (cold-digest)**: old intents / facts that have been inactive for a long time are folded into digest nodes shown in `graph_overview`. Original nodes are kept permanently and can be fully restored by id (lossless storage, only the presentation is compressed, folding is reversible). Hot/cold is determined by reverse reachability, where any live branch makes a node hot, with R=6 rounds of debounce and connected-component grouping. Background compaction (minor folds uncovered cold blocks, major re-compacts from source to merge fragments) includes an activity re-check and cooldown mutual exclusion, so it never touches the hot path and never overwrites revived nodes. The overview provides `cold_digests` and an asset-indexed `cold_index`, and `expand_digest` / `expand_index` handle restoration. Overviews of linked / inherited tasks also reuse their own folded views, and `expand_digest` supports read-only cross-task restoration. `expand_digest` / `expand_index` are only given to the planner and main agent, not to workers. All of this comes with migrations for old databases.
- `graph_overview` outputs the full `finding_list`: findings are the task's highest-value output and a single task usually does not have many, so they are now included in full in the overview (unlike facts, which only show the recent window). The planner/worker can see all confirmed findings at a glance every round without calling `list_findings`. Each entry is trimmed to `{id, summary, evidence?, from_intent?, assets?}`, where affected assets are given as readable content (url / domain / ip:port) rather than bare ids.

#### Changed Features

- `graph_overview` no longer lists `hosts` flat: the coverage block drops the host list (in large-scope tasks it carried up to 500 host strings every round, of limited value for planning decisions) and keeps only `host_count`; specific hosts can be queried with `list_assets` on demand. A new top-level `done_intents_total` (total number of finished intents) sits alongside `recent_done_intents`, which is truncated to ≤15, so the planner knows whether anything was cut off when deduplicating.

### Tools

#### Changed Features

- The default binding of `add_company_scope` moves from worker to planner: defining a company's asset scope is the responsibility of planning / the main controller / Auto, while workers only execute exploration. Seed default bindings for new databases are mainagent/planner/auto; old databases get a one-time migration.
- The planner is bound to `list_assets` by default: it now has both `list_assets` (DSL search over the whole store) and `list_untested_assets` (untested within scope). Old databases are backfilled once without overriding user unbindings.

### Tasks

#### New Features

- New "Running Workers" column in the task list: counts the task's intent nodes with `state='running'`, using exactly the same definition as "Running Workers" in the task details overview; shows 0 when no Worker is running.

### Network

#### New Features

- New **global egress proxy** setting: all target traffic can leave through a single global proxy (http/https/socks5, with `user:pass` support). When traffic capture is on, it serves as the upstream of the MITM recording proxy (traffic is recorded as usual and then sent out through the proxy; both the intercept and pass-through paths go via the upstream, so the source IP is not leaked). When capture is off, it is injected directly into the agent's bash environment and WebFetch (`proxyEnv` adds `ALL_PROXY` to support socks5). The setting is stored in the settings KV table (no migration needed). The frontend System Configuration page gains a "Global Proxy" card, independent of the web search proxy and the LLM proxy.

### UI

#### Fixed Issues

- Corrected semantic errors in intent status labels: `exhausted` "Exhausted" → "Budget exhausted" (it actually means cut off midway by the step / time budget with only partial results written back, not that the direction has been fully explored), `blocked` "Blocked" → "Execution error" (it actually means model / API / network failures exhausted their retries and the intent was barely explored, not that the target / a WAF blocked it). Also added the previously missing `stopped` "Stopped" (work stopped manually by the user).

### Dependencies

#### Changed Features

- Upgraded norma to v0.3.4: MCP tool output gains truncation and spilling to disk (see `651b961`); the later v0.3.6 supports in-place wall-clock wrap-up.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.7] - 2026-08-31

### LLM

#### New Features

- Model configurations gain an "Output limit", and you can choose which request field name carries it. The limit caps how many tokens a single reply can generate and is sent with each request; 0 (default) = do not send the field and let the server default decide. It is not the same as the "Context window": the latter is the model's total capacity, used only locally to compute the compaction threshold, and never appears in requests. The field-name switch only matters for the `openai` (Chat Completions) format: empty (default) sends `max_tokens`, which is the only one most compatible gateways recognize; OpenAI's official reasoning models (o series / GPT-5) conversely only accept `max_completion_tokens` and fail with `unsupported_parameter` when given `max_tokens`, so such endpoints need to be switched to the new field manually. The two other formats have fixed field names (`max_tokens` for Anthropic, `max_output_tokens` for the Responses API), so for non-openai formats the switch is greyed out and cleared on save. This also completes a path that had never been connected: none of the five places (planner / worker / chat / main Agent / goal decomposition) ever set an output limit; the openai family never sent one at all, and Anthropic fell back to the SDK's 8192. Adding the setting without wiring this up would have meant a filled-in number had no effect. The value is now resolved every round from the configuration, just like "Streaming output", so it takes effect on the next round after a failover switch. Behavior of old databases is completely unchanged after upgrading (new columns default to 0 and an empty field name).
- When you click "Test" in the admin UI, the status code and raw gateway response body of each HTTP attempt are written to the server log (body trimmed to 4K), making it easier to diagnose 401s, quota messages, empty frames, HTML pages being returned, and so on, instead of only seeing the ok / err collapsed in the UI. This log does not depend on the "LLM recording" switch.

#### Changed Features

- The task LLM configuration chain can now be modified in any state, no longer restricted to "running / paused / chain exhausted": after a task ends (done / failed / timeout), main Agent conversations still use this chain, and previously when a model on the chain had problems it could neither be changed nor could the interaction continue. The terminal-state checks in both the backend HTTP handler and the DB transaction were removed, and the frontend dialog also allows editing and saving for terminal tasks. Saving for a terminal task no longer reopens quota-blocked intents (those intents would be moved to open with no worker to execute them, and would no longer qualify for "re-run intent"). To keep going, still use re-run intent / add goal, which bring the task back into the running state.

### Agent

#### Changed Features

- "Message a running Worker to adjust its direction" now reuses the existing pause / resume + transcript resume mechanism, behaving the same as main Agent conversations. Previously it used a home-grown intervention persistence protocol that involved scheduling barriers, the resume flow, and more than ten activity query filters. Now the message is injected via the next round's input, and the intent runs directly in a dedicated goroutine, not limited by the 3-slot worker pool, running as soon as it is sent. The frontend keeps the message box and restores the "Continue directly" button, and sending is carried over SSE. No DB schema changes. Trade-off: messages live only in memory without crash recovery, and when a message is sent the task may briefly exceed its concurrency by one worker (a low-frequency scenario, acceptable).

### Tasks

#### Fixed Issues

- Fix out-of-memory (OOM) crashes when archiving large tasks: archiving now streams the snapshot instead of reading the whole task into memory at once. Three recovery gaps on the cold archive path were also closed: in modern installs traffic lives only in SQLite, and a crash between the PostgreSQL commit and the SQLite commit used to leave an archived task's traffic stranded in hot storage with no way to recover it. Now a staging journal is written whether or not a historical directory exists, and a missing `journal.json` is treated as discardable.
- Fix the system lagging when there are many tasks: loading conversations and loading the UI had noticeable delays. Queries for the task list, task context, and exploration records were optimized together, and the frontend dashboard, conversation page, and task details page now issue fewer duplicate requests.

### Assets

#### Changed Features

- Removed the "at most 256 rules" limit on company asset scopes: companies whose scope is entered one IP / domain at a time easily hit this limit and then had to be split into several companies, while the scope itself is not slower just because it has more entries. The limit was removed in all three places (frontend, backend, and demo mock). Each rule is still limited to 1024 characters, and the 2 MiB request body limit is kept as a safety net (roughly forty to fifty thousand rules).

### Skills

#### Fixed Issues

- Fix uploading a skill archive failing with "Upload failed: zip: unsupported compression": the Go standard library only ships Store / Deflate decompressors, so bzip2 and Zstandard archives written by compression tools at non-default levels could not be extracted. These two decompressors are now added (pure Go implementations, no new external dependencies). For methods that really cannot be extracted, such as Deflate64 / LZMA / XZ / PPMd, as well as encrypted archives, a localized message is now reported before extraction, naming exactly which file uses which compression method and how to repackage it, instead of throwing the low-level English error at the user.
- Fix file name validation inside skills rejecting Chinese file names as illegal: path validation used to be an ASCII allowlist of `[A-Za-z0-9-_./]`, so if the archive contained even one file with a Chinese name (something like `reference/notes.md` written in Chinese), the whole upload failed with "archive contains illegal paths". It is now a Unicode denylist: file names in any language and spaces are allowed, while control characters, invalid UTF-8, zero-width and bidirectional control characters (RLO file name spoofing), `\ % # ? * : " < > |`, as well as `..` / absolute paths / empty path segments are still rejected, so path traversal protection is unchanged. Skill names are relaxed likewise: ASCII is still limited to lowercase letters, digits, and hyphens (the agentskills.io spec), non-ASCII letters such as Chinese can be used directly in skill names, but spaces, dots, and path separators are not accepted.
- Fix Chinese archives created by Windows compression tools having garbled file names or being rejected outright after extraction: such zips do not set the UTF-8 flag and write file names in GBK, so they are now decoded with a GBK fallback before path validation. Quoted frontmatter such as `name: "<Chinese skill name>"` also yields the skill name correctly.

### UI

#### New Features

- The Findings page gains an "All findings" flat view, made the default, switchable with the original "Grouped by task" view via tabs in the page header: in the grouped view you have to expand each task to see its findings, which is a detour when you just want to scan the list across tasks. The flat view is one large cross-task table (10/20/50/100 per page), with exactly the same behavior as the grouped view: select to export, expand rows inline to see evidence and the detailed report, edit name/category/severity inline, change disposition status, drill down, and delete. Both views share the stats cards and filter bar, switching does not lose filters, and the current view and filters are remembered locally. Polling only hits the current view, and inline edits are written to both caches, so switching over never shows stale data.
- The Findings page gains a "By asset" view: an asset tree on the left (company → root domain / IP → subdomain → service → endpoint; the company level only appears when the asset actually belongs to one), and on the right the findings under the selected node's entire subtree, sharing the same table and filters as the other two views. The tree only contains assets with findings, with ancestor chains filled in as needed (even if a finding hangs only on the deepest endpoint, the levels above are still assembled), and node counts are subtree aggregates deduplicated by finding; findings whose asset has been deleted or that never had an associated asset go into an "Unassociated assets" bucket. Unlike the other two views, the asset view does not poll: it queries only when entering the view, changing filters, adding/editing/deleting findings on the page, or clicking the refresh button on the tree, since the tree is a navigation structure and does not need to be recomputed every 5 seconds. Each tree level only shows the increment relative to the level above (subdomains without the root domain suffix, services shown as `https :443`, endpoints showing only the path), with the full value in the hover tooltip and breadcrumbs. When there are too many nodes, entire endpoint/service levels are dropped with a notice, and the counts are still included in the upper levels.

#### Fixed Issues

- Fix the session transcript being squeezed and partly hidden in session details on mobile: on narrow screens the session list is collapsed to give the width to the transcript itself.

### Dependencies

#### Changed Features

- Upgraded norma v0.3.2 → v0.3.3: new `Config.MaxTokensField`, which lets the output limit for OpenAI Chat Completions be sent as `max_completion_tokens` instead (reasoning models only accept this key). The two keys are mutually exclusive and only one is sent; the default is still `max_tokens`.
- Upgraded `golang.org/x/mod` v0.37.0 → v0.40.0, fixing two dependency security alerts.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@neouks](https://github.com/neouks)
- [@begininvoke](https://github.com/begininvoke)

## [0.3.6] - 2026-08-27

### LLM

#### Fixed Issues

- Fix the "non-streaming" switch reverting to "streaming" when reopened after saving (#69): the DTO of the configuration list endpoint was missing the `streaming` field, so the response never returned it, and the frontend read `undefined` and fell back to the streaming default. The actual write and DB storage were fine; the value just could not be read back. The field was added back to the DTO (without `omitempty`, since `false` must also appear in the response).
- The connection test now verifies that the model actually replies, and tests using the configuration's real send/receive mode (#65): previously it only checked whether HTTP succeeded, so when the request went through but the model replied with nothing (thinking burned the whole budget / the body was swallowed by a safety policy / a compatibility layer dropped `content`), it still reported "Connection successful", inconsistent with the "no reply" behavior in sessions. The test also always used streaming, so non-streaming configurations were really testing a different channel. Now an empty reply is a failure, a successful test shows the model's reply in the message, and the current streaming switch is passed into the test, so "test passed" matches "the session works".

### Agent

#### Changed Features

- `list_facts` now uses pagination + keyword filtering, preventing a single call from blowing up the context when there are many facts (#74): it returns the latest 20 by default, supports `limit` (max 100) / a `before` cursor / `q` summary keyword, and returns `{facts, total, has_more, next_before}`. An overly long summary is truncated by character count (the full text is still available via `node_detail`). The worker / planner prompts were updated with the pagination semantics. Old databases get a one-time migration that refreshes the new parameter schema into the tool catalog table (`SeedTool` only inserts the first time; otherwise the tool management page would show "No parameters").

### Tools

#### New Features

- The "Tool Executions" page gains tool call statistics (#72): the "Stats" button in the toolbar opens a dialog showing, per tool, the call count, share, and failure count (sorted by count, descending). It uses the list's task / keyword filters, covers the entire result set rather than the current page, and is only fetched when the dialog opens.

### Dependencies

#### Changed Features

- Upgraded norma v0.3.1 → v0.3.2: fixes reasoning/refusal being silently dropped from OpenAI-family responses (Responses gains `reasoning_text`), deduplication of the three reasoning field names, bounded retry on empty responses (zero content blocks), and gateway 400s caused by the compaction boundary splitting tool pairs (also repairing existing orphans already baked into transcripts).

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)

## [0.3.5] - 2026-08-25

### LLM

#### New Features

- Each LLM configuration can switch between streaming and non-streaming (streaming by default): on uses streaming SSE; off uses true non-streaming (`stream:false`, returning the complete JSON in one go), which works around some gateways' poor SSE implementations (empty frames, dropped thinking fields) at the cost of losing live progress and live token counting during a run. worker / planner / mainagent / chat / goals all read the value dynamically from the currently active configuration; the three Provider wrapper layers `llmpool` / `llmrec` / task runtime are all compatible with non-streaming; `llm_profiles` gains a `streaming` column, added to old databases via `ALTER` (default `true`, so old configurations are unaffected).
- LLM configurations in the OpenAI Responses API format: each configuration gains a third format, `openai-responses` (calling `POST /v1/responses`), alongside Chat Completions / Anthropic; `BaseURL` normalization, default model `gpt-5`; the `format` constraint of `llm_profiles` adds `openai-responses` with an idempotent migration for old databases; the frontend format dropdown gains "OpenAI (Responses API)". Dependency upgraded to norma v0.3.1 (including a fix for passing back `reasoning_content`).
- Record raw HTTP of LLM requests/responses: the real wire body is captured at the HTTP transport layer, preserving tool schemas, `tool_use` blocks, and raw SSE frames that the normalized view cannot show; each of norma's internal retry attempts is kept separately. `llm_records` gains two columns, `raw_request` / `raw_response`, added to old databases via `ALTER`. The detail panel of the recording page gains a "Raw" view toggle and copy buttons for request/response (with an `execCommand` fallback for non-secure contexts).

### Conversations

#### Changed Features

- Multi-select in the session list becomes a "Select" mode toggle: the default list no longer shows a checkbox on every row (a cleaner look), and the header becomes "N total + Select" button. Clicking "Select" enters selection mode (checkboxes, select all, bulk delete); "Done" exits and clears the selection; after a bulk delete fully succeeds it exits automatically (if anything fails it stays in selection mode for a retry). Single-item rename / pin / delete still use each row's ⋯ menu.

### UI

#### Changed Features

- Improved task management, session actions, and traffic viewing (#57): task list column sort preferences are persisted, inline rename is triggered directly by an icon (no longer via a menu), and sheet interactions and traffic viewing details were polished.

#### Fixed Issues

- Worker asset tags only show domains and IPs, and empty tags are handled correctly.

### Agent

#### New Features

- The planner gains a "quantitative acceptance check" when judging goals: when a goal contains quantifiable acceptance criteria (asset test coverage reaching X%, capturing N flags, obtaining some privilege), the measured values in `graph_overview` (`coverage.pct`, finding counts, and so on) must be checked before `prove_goal`. If the measured value falls short, `prove_goal` is forbidden and intents must be dispatched to close the gap instead; the goal must not be marked met early on the grounds that "the main part is done / it is mostly achieved". This fixes a goal requiring 100% coverage being judged complete when the measured coverage was only 40%.

#### Changed Features

- Rewrote the criteria for "0 intents this round" in the planner prompt: the original text described 0 intents as "the most common and most important principle", which made the planner give up too early while the goal was unmet and untested surface remained in scope. Now 0 intents should be produced only in two specific situations: (1) every direction it can think of is already covered by open/running/recent_done intents; (2) the next step depends on output from a currently running work that has not appeared yet (it should wait for that to finish and plan on the next wakeup after the graph updates). A reverse constraint was also added: if there truly is a new direction that is not covered and does not depend on running work, or the goal is unmet and untested surface remains, do not stop just because "0 intents is common".
- Strengthened the "evidence threshold for negative conclusions" in the worker prompt: for negative conclusions such as "not injectable / port closed / no login entry point", which could make the planner abandon an entire direction, the worker must exhaust reasonable techniques within the intent (different encodings/parameters/paths/methods) before concluding. If the techniques were not exhausted or the evidence is weak, it must be marked `confidence=inferred`, avoiding a hasty `observed` negative that seals off a whole avenue (wrong negatives early in a task especially lead the direction astray and are hard to self-correct).
- The planner / worker default prompt changes above are appended as new versions and made current via one-time migrations (`reseedPlannerPrompt` / `reseedWorkerPrompt`, each guarded by a settings flag). Old versions stay in the version history, and users who customized their prompts can restore them from the version records.

### Operations

#### New Features

- New `reset-password.sh` to reset the administrator password (username fixed as `ARTEX`): supports both local and docker deployments; connection information can be specified explicitly or read automatically from `--dsn`/`$ARTEX_PG_DSN`/`config.json`. It uses `pgcrypto` inside the database to generate a bcrypt hash compatible with backend login and writes it back to `settings.auth.password_hash`; no service restart is needed after resetting. The password is passed via an environment variable, never appears in the process argv, and is escaped to prevent injection.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@neouks](https://github.com/neouks)

## [0.3.4] - 2026-08-24

### UI

#### New Features

- After selecting multiple tasks in the task list, their category can be changed in bulk; the target category can be "Uncategorized" to move tasks out of their current category. The whole batch is written in one transaction, and the only possible failures are tasks deleted after being selected.

#### Changed Features

- The "Task category" field when creating a task changes from a dropdown to a searchable input: typing filters existing categories, and a name that does not exist yet is created and selected immediately on Enter (or by clicking "Create" in the dropdown). The selected item is shown as a removable tag; still limited to a single category.

### Conversations

#### Fixed Issues

- Fix sending a message being blocked with "LLM not configured, cannot chat" when the session has a selected LLM configuration but there is no globally active configuration. The pre-send check only looked at the globally active configuration, while actual execution prefers the configuration selected for the session, so the two resolution paths were inconsistent. They now share the same logic (session/Agent binding first, global as fallback).
- The message shown when chatting is not possible is now broken down by state: with no configuration at all it says "Add a configuration"; with configurations but none active it says "Activate one or assign a configuration to this session"; instead of always showing "Not configured", which makes the problem easier to locate.

### Agent

#### New Features

- For tasks whose goals are all met, intents dispatched by the main Agent via `add_intent` can be picked up and executed directly by Workers and stop once done: in this state the Planner no longer runs (a task with no open goals does not enter planning), preventing it from re-judging the goals as met and cancelling the freshly dispatched intent; once the frontier drains, the task returns to completed. Before dispatching an intent, the main Agent asks the user, based on the intent's content, whether to register it as a formal goal; if registered, the task resumes regular autonomous planning.

#### Changed Features

- When `step_ids` for `get_worker_trace` / `get_task_worker_trace` exceeds the per-call limit (5), it no longer errors out; instead it returns the full content of the first 5 steps and uses `returned_step_ids` / `omitted_step_ids` / `notice` in the result to say which were fetched and which were not, adding "no need to fetch more if this is enough". Duplicate and invalid ids are deduplicated and removed before counting.

#### Fixed Issues

- The task list is now sorted by task id descending (newest first), replacing the previous sort by creation time. Multiple tasks created at the same moment had identical timestamps and an unstable order, which, combined with polling every 10 seconds and the random iteration order of an in-memory map, made them keep swapping places in the list.

### Assets

#### Fixed Issues

- Fix company attribution recomputation being broken by a single dirty row: when `assets.ip` contained a hostname (written by the Agent or the assets API), `a.ip::inet` threw `22P02`, causing adding/editing company asset scopes and deleting companies to fail entirely and roll back. It now uses the safe conversion `try_inet()`, so invalid values are skipped instead of aborting the whole statement.
- Unparseable `ip` values are no longer skipped silently: after saving a company scope, a clear message says how many assets have an `ip` that is not a valid IP (with specific ids and values), warning that these assets will not be attributed by IP/CIDR rules. The same information is also written to the server log, covering paths without a frontend response (deleting a company, scopesentry sync, Agent writes).
- IP/CIDR matching for task test scopes also switched to `try_inet()`, replacing the previous regex guard that only checked the character set (hostnames made entirely of hex letters, such as `abc.def`, still slipped through and triggered the same error).

#### Changed Features

- The `ip` field of `ip`, `service`, and `endpoint` assets no longer accepts hostnames: `insert_assets` and the assets API return a per-entry error with an `index`, along with how to fix it (use `type=subdomain` with `domain` instead, or resolve the A/AAAA records first), so the Agent can correct it and re-insert on its own. Other assets in the same batch are unaffected and stored as usual.

### Contributors

- [@neouks](https://github.com/neouks)

## [0.3.3] - 2026-08-23

### Worker

#### New Features

- Running Workers can be paused, resumed, and cancelled individually; pausing keeps the intent, facts, and findings, while cancelling transactionally cleans up the current intent and its direct output after execution exits.
- Added the `paused` intent state, execution fences, and named termination reasons, preventing late blackboard writes after pause, cancel, or task deletion.
- Added an optional task concurrency limit; creation, resume, finding drill-down, and queue backfill all go through a persisted FIFO admission path.

#### Changed Features

- The default wall-clock duration of a single Worker run changed from 600 seconds to 1200 seconds; after a timed-out task is revived, the clock restarts on the next real execution.
- The real execution state of Workers, the Planner, and the main Agent now drives the task status badge, fixing the badge still showing "Idle" while a Worker was running.
- Worker sessions keep per-item controls and the token summary for the current session; the model name moved to the right of the current session title.

#### Removed Features

- Removed Worker multi-select, select all, and the bulk pause/continue UI, along with the Worker bulk control API and mock contract.
- Removed the token badge and tooltip from Worker list rows; the underlying full token ledger and task aggregation endpoints remain.

### LLM

#### New Features

- Tasks support an ordered LLM configuration chain; when a provider quota shortage is clearly identified, it automatically switches to the next configuration and persists the current configuration, exhaustion state, and error summary.
- Running and paused tasks can edit the full configuration chain, reorder it, and manually switch the current configuration, effective from the next LLM call.
- Automatic switches, manual switches, and full-chain exhaustion are written as structured system activity and pop up deduplicated reminders through the task activity stream.
- Added a task role model resolution endpoint that resolves the configuration and model the Main Agent, Planner, and Worker will use on their next call.
- Added an optional global LLM Pool with configurable call order, designated model failure fallback, health status, cooldown recovery, and manual reset.
- Added an always-on LLM usage ledger aggregating input, output, and cache tokens by task, session, model, and configuration.

#### Changed Features

- Goal decomposition, the Planner, Workers, and the main Agent share the task-level LLM runtime (see the resolution priority below).
- Failover only responds to explicit quota, balance, or billing errors; ordinary rate limiting, authentication, network, server, and context errors no longer cause incorrect switching.
- The LLM configuration page becomes a list of configuration cards with editing in a right-side drawer, and offers Pool round-robin order, priority, exclusions, health status, and recovery actions.
- Chain exhaustion information wraps on narrow screens; the current model changes from an icon in the session list to a text label next to the current session title with a full tooltip.
- The order in which roles within a task resolve their LLM is now "Agent binding → task configuration chain → global": a role explicitly bound to a model always runs on that model, unbound roles fall through to the task chain, and if the task chain is empty they fall through to global.
- Leaving the outbound proxy empty means a direct connection, no longer falling back to the `HTTP_PROXY`/`HTTPS_PROXY` environment variables (an explicit `ARTEX_LLM_PROXY` is unaffected); the proxy input supports `socks5://user:pass@host:port` with credentials.

#### Fixed Issues

- Transient streaming failures before commit (before any output has been produced) are retried safely with backoff on the same provider, greatly reducing cases of "only ran one or two tools, then stopped with no summary and terminal state `model_error`". Quota exhaustion, context too long, and deterministic 4xx errors are not retried and are still handled by failover and compaction recovery respectively.

#### Removed Features

- Removed the LLM icon indicator from the session list to avoid confusion with Worker status icons.

### UI

#### New Features

- Tasks support creating, renaming, deleting, and filtering global categories; a category can be chosen directly when creating a task.
- Added global task template CRUD and a right-side management drawer; creating a task can load a preset description and goals, and the current content can be saved as a template.
- Creating a task supports linking multiple source tasks and multiple company asset scopes; company scopes are entered in a single multi-line text box that automatically recognizes domains, URLs, IPs, CIDRs, ICP numbers, and company keywords.
- Task test assets can be added and removed live, recording sources such as manual, company, inherited, or discovered by the Agent; the Worker session title shows the current test asset and a source summary.
- The Findings page is grouped by task with independent pagination within each group, and supports writing a description for a finding and creating a high-priority drill-down intent.
- Conversations support rename, pin, unpin, and delete; the task list supports bulk pause and continue for the current page.
- Traffic details and tool execution details become right-side drawers; HTTP messages fill in `Host` and highlight the request line, status code, headers, JSON, and markup bodies.
- The task list's actions column gains "Details" and "Pause/Continue" buttons; the session send key can be configured in System Settings (`Enter` / `Cmd+Enter`, etc.), and the web search section gains a proxy input.
- The badge to the right of the session title now shows the LLM configuration name, with the model ID moved to a hover tooltip; tasks can have an optional name, and the task list gains a name column and search (falling back to the description when empty).
- The Skills page adds usage count, last used time, and missing dependency statistics, making it easier to find skills that are not taking effect or not installed.

#### Changed Features

- Task titles become focusable links to details; task assets, company assets, finding task groups, and findings within groups use real server-side pagination, stable sorting, and exact totals.
- Creating a company uses a right-side drawer, and scope entry is unified into a multi-line text box with live recognition, validation, and type preview.
- The main Agent input box auto-grows, sends on `Enter`, inserts a newline on `Shift+Enter`, and avoids accidental sends during Chinese IME composition.
- Agent previews, task reports, and related details all use the shared Markdown renderer; delete confirmation, long errors, and mobile drawer widths were fixed consistently.
- The task template picker displays and searches by template name and submits the template ID; the system's original font size was restored, and the app version is shown consistently as `0.3.3`.
- The task total and current session tokens only highlight the input, cache read, and output values; the send button uses a simpler up-arrow icon.
- The test scope in the task overview shows the company name instead of the ID.

#### Fixed Issues

- Ordinary text containing dots is no longer misidentified as an ICP registration number.
- Fix name collisions in the variable catalog with global runtime variables (such as `{{.Now}}`) causing duplicate keys to render in the Agent editor's variable list.

#### Removed Features

- Removed the separate "Enter" button on task cards; clicking the task title opens details.
- Removed the dashboard "New task" button, the Logo URL input when creating a company, and the finding count badges at the top of the Findings page and in task groups.
- Reverted the style that increased the global font size by 10%, and removed the Worker checkbox, model icon, and per-row token stats from the session list.

### Agent

#### New Features

- A new task can be linked directly to multiple existing tasks, inheriting live and read-only the goals, facts, findings, completed intents, asset scopes, and blackboard context of its direct source tasks.
- Blackboard read tools support on-demand queries of source task nodes, facts, findings, and execution traces; inherited nodes carry a source marker and all write tools refuse to modify them.
- Company scope tools support domains, URLs, IPs, CIDRs, ICP numbers, and company keywords; keywords serve only as scope hints for the Agent and do not take part in automatic asset attribution.
- Finding drill-down creates, in the original task, a high-priority manual Worker intent with an asset anchor and a `derived_from` edge.
- The overview gains a "Goal management" card for viewing, adding, editing, and deleting goals manually; adding or editing notifies the Planner and revives the task, while deleting hard-deletes the goal node (cascading to edges and anchors) without reviving.
- The main Agent gets the `steer_work` tool by default, which injects course-correction instructions into a running Worker in real time without interrupting it or losing progress (still verifying that the intent belongs to this task).

#### Changed Features

- Intents from source tasks do not enter the new task's frontier; the new task keeps its own exploration, execution queue, working directory, and conversation history.
- Deleting a running intent no longer destroys data: it is stopped as `stopped`, a deletion reason is required, the reason is attached to the intent as a fact and written into the payload, and the planner perceives it as a `cancelled` trigger (keeping the intent content and reason).
- Main Agent conversations are now driven by the server-side activity stream, and input can be recovered when sending fails; opening a session automatically scrolls to the bottom and keeps the last reply visible after details are lazy-loaded.
- Pausing a task terminates the current Main Agent, Planner, and Worker calls, but does not prevent the user from starting a new main Agent orchestration session while paused.
- Cancellation, shutdown, and stream interruption all preserve the real termination reason, generated content, number of rounds, elapsed time, tokens, and unreturned tool calls.

#### Removed Features

- Removed optimistic message echo in the main Agent client, avoiding duplicate messages and cross-session streams during pause, failure, or concurrent activity.

### Constraints

#### New Features

- The goal decomposition stage first extracts operating constraints (allow/deny) before decomposing goals, and the main Agent can add more at runtime. Constraints are injected into the Planner and Worker system prompts with the highest priority; after de-biasing, diversity and breadth-first exploration explicitly yield to the constraints.
- The overview gains a "Constraint management" card and create/update/delete endpoints; constraint injection can be toggled separately for the Planner and Worker (both on by default, read every round, effective immediately). The new table `task_constraints` uses `CREATE TABLE IF NOT EXISTS`, so old databases get it created automatically.

### Interception

#### New Features

- Command interception adds model fallback approval on top of regex/string rules: when no rule matches, a model makes an `ALLOW`/`ASK`/`DENY` semantic decision, with configurable fallback action on failure and action on approval timeout. The interception page is split into two tabs, "Interception rules / Model configuration", and model decisions are labeled with a `[Model]` prefix and the reason.

#### Fixed Issues

- Hardened judge output parsing so that a correct `DENY` decision is not mistaken for an approval.

### Traffic

#### Changed Features

- Traffic recording now stores each whole exchange in SQLite (large bodies overflow into a blob bucket deduplicated by hash), with a trigram full-text index on text bodies supporting arbitrary substring and Chinese search. Deletion becomes a single SQL transaction, dropping from hours to milliseconds without pausing recording in the meantime. Added streaming download of large bodies and full-text parameters for `traffic_search`; old file-tree data needs no migration and can still be read, searched, and deleted.

### Tasks and Assets

#### New Features

- Task creation gains an "Asset coverage" switch (on by default): when off, coverage is neither computed nor shown, the situation graph shows only assets, `task_scope` is not accumulated automatically, and related tools are removed from the Planner / main Agent; company association is not affected by this switch.
- Each asset in `insert_assets` gains a `related` flag (default `true`): effective only when coverage is on; `false` stores it only in the shared asset store without counting toward this task's coverage (for example side sites or unrelated assets discovered along the way).
- Company scopes and task test assets uniformly support text recognition of domains, URLs, IPs, CIDRs, ICP numbers, and keywords; domains/IPs can create or reuse global assets, while CIDRs/ICP numbers/keywords are kept as task scope context.

### Build

- `build.sh --release` builds Linux amd64/arm64, macOS amd64/arm64, and Windows amd64 in one go, and produces zip release packages that include `skills/`, configuration examples, and the README.
- Uses the Go linker to strip debug information and produce zip release packages; UPX becomes explicitly optional, avoiding segfaults at startup of its self-extracting ELF on some Linux environments.
- The release workflow runs a startup smoke test on the Linux amd64 binary and ships `SHA256SUMS` with the release packages.

### Contributors

- [@neouks](https://github.com/neouks)

## [0.3.2] - 2026-08-20

### Added

- Creating a task supports linking multiple existing tasks, inheriting live and read-only the facts, findings, completed intents, asset scopes, and blackboard context of the direct source tasks; the new task still uses its own execution queue, working directory, and session history.
- Tasks support an ordered LLM configuration chain. When a provider quota shortage is clearly identified, it automatically switches to the next configuration and persists the current configuration, exhaustion state, and structured audit activity.
- Running and paused tasks can edit the LLM configuration chain, reorder it, and manually switch the current configuration; automatic switches, manual switches, and full-chain exhaustion are shown on the task details page.
- Running Workers can be paused, resumed, and cancelled. Pausing keeps blackboard data; cancelling transactionally cleans up the intent and the facts, findings, and execution records it directly produced after the Worker stops writing.
- Deleting a task can optionally also clean up associated assets, traffic, findings, and task files on disk, with an added deletion barrier, concurrency protection, and auditable deletion statistics.
- Added an optional task concurrency limit; new tasks beyond the limit queue in FIFO order and start automatically once a run slot is freed.
- Added task asset pagination, company asset pagination, task category statistics, and a paginated intent mock contract.
- Added the `build.sh` single-binary build script, supporting static frontend export, asset embedding, cross-platform targets, and build version injection.

### Changed

- The task-level explicit LLM configuration chain coexists with the existing global LLM Pool; the explicit chain keeps strict quota failover semantics, and without an explicit chain the Agent binding and global configuration rules apply as before.
- The main Agent input box supports auto-growing multi-line input, sends on `Enter`, inserts a newline on `Shift+Enter`, and avoids accidental sends during Chinese IME composition.
- The Planner, Workers, and the main Agent share the task-level LLM runtime; the task chain uses the smallest context window among candidate models as the safe compaction threshold.
- The task details page shows running, idle, and paused states based on the real LLM call status; facts, findings, intents, asset references, and graph nodes from source tasks are consistently marked with their source and kept read-only.
- Agent previews, task reports, and related detail views all use the shared Markdown rendering component.
- LLM model configuration uses card and drawer interactions, and the model list scrolls independently within the drawer.
- Pausing a task no longer blocks main Agent conversations: main Agent orchestration sessions are independent of task pausing, and new messages can still be sent while paused (pausing only terminates the round currently in progress).
- The default wall-clock duration of a single Worker run changed from 600 seconds to 1200 seconds.

### Fixed

- Removed optimistic echo from the main Agent console in favor of rendering purely from server data, fixing messages getting jumbled or mixing in content from other sessions in scenarios such as pausing or send failures.
- Opening a main Agent session scrolls to the bottom by default and fully shows the last reply: after the full content of the last reply is lazy-loaded and expanded, it automatically sticks to the bottom instead of being pushed off screen.
- Fixed the main Agent session continuing to run after the task was paused, and the main Agent not being stopped when the orchestration Agent paused a task.
- Fixed the task status badge and action buttons being out of sync when the task completed or the Planner, Workers, or main Agent were actually running.
- Fixed possible late blackboard writes or leftover files between Worker cancellation, task deletion, and concurrent writes.
- Fixed Markdown preview not working, long text overflowing delete confirmations, mobile widths, and some misaligned buttons on task details.
- Added named termination reasons to every Agent cancellation path; activity details can show who cancelled, the terminal state, number of rounds, elapsed time, token usage, and unreturned tool calls.
- Fixed a race where the parent context could pre-empt and overwrite the named `shutdown` reason during backend shutdown, and Chinese activity summaries being truncated by bytes and producing garbled text.
- Fixed cancellation events with partial streaming output losing the real termination reason, while also keeping the content generated before cancellation.

### Contributors

- [@Autumn-27](https://github.com/Autumn-27)
- [@neouks](https://github.com/neouks)

[Unreleased]: https://github.com/Autumn-27/ARTEX/compare/v0.3.10...HEAD
[0.3.10]: https://github.com/Autumn-27/ARTEX/compare/v0.3.9...v0.3.10
[0.3.9]: https://github.com/Autumn-27/ARTEX/compare/v0.3.8...v0.3.9
[0.3.8]: https://github.com/Autumn-27/ARTEX/compare/v0.3.7...v0.3.8
[0.3.7]: https://github.com/Autumn-27/ARTEX/compare/v0.3.6...v0.3.7
[0.3.6]: https://github.com/Autumn-27/ARTEX/compare/v0.3.5...v0.3.6
[0.3.5]: https://github.com/Autumn-27/ARTEX/compare/v0.3.4...v0.3.5
[0.3.4]: https://github.com/Autumn-27/ARTEX/compare/v0.3.3...v0.3.4
[0.3.3]: https://github.com/Autumn-27/ARTEX/compare/v0.3.2...v0.3.3
[0.3.2]: https://github.com/Autumn-27/ARTEX/compare/v0.3.1...v0.3.2
