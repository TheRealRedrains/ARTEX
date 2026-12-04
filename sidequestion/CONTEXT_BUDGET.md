# Long side-question conversations and context budget

Fixed on 2026-09-11. The original implementation treated the character count of the request JSON directly as tokens and inherited the main task's 32K output reservation, so normal side questions were rejected prematurely when there was a lot of HTML, JS, or tool output.

## Review of open-source implementations

- [Grok CLI side-question context](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/agent/agent.ts#L739): extracts excerpts from recent user and assistant text, with a character budget of about 2000 and at most 400 characters per entry. This path does not maintain a continuous side Q&A history.
- [Grok CLI independent request](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/utils/side-question.ts): independent cancellation signal; output capped at 2048 tokens when the model supports it; no tools provided.
- [Grok CLI main-session compaction](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/agent/compaction.ts): estimates tokens, keeps recent content, folds new content into the previous summary, and handles truncation across turns.
- [OpenCode session compaction](https://github.com/anomalyco/opencode/blob/b3f1a96c6dd7adeb28b36dd11add1998fc84d67b/packages/core/src/session/compaction.ts): full-request estimation, output/buffer reservation, recent content plus a rolling summary, tool-free summary requests; by default this implementation uses a recent budget of 8000 and a summary output cap of 4096 tokens.
- [OpenCode overflow recovery](https://github.com/anomalyco/opencode/blob/b3f1a96c6dd7adeb28b36dd11add1998fc84d67b/packages/core/src/session/runner/llm.ts): overflow recovery is only attempted before assistant output has started, and the recovered call does not re-enter the same overflow recovery path.

ARTEX adopts the independent output budget, recent content with a rolling summary, and bounded recovery. It keeps norma v0.3.6's structured messages and tool pairing, does not copy Grok's text excerpts, and does not write OpenCode-style main-session compaction events into the ARTEX main transcript.

## Request budget and execution

- Messages use norma's per-content-block UTF-8 byte estimate with a 4/3 margin; system prompts, tool schemas, and message envelope overhead are counted on top. The estimate is not an exact model token count.
- Side-question output is capped at 8192 tokens by default and never exceeds the output cap already set in the main configuration. The service environment variable `ARTEX_BTW_MAX_OUTPUT_TOKENS` can set a cap between 256 and 32768; it does not change the product's default model or the main task's parameters.
- The input budget is the context window minus the output cap and a safety margin; an unknown window uses the platform default of 200K. The safety margin is 5% of the window, at least 128 and at most 8192 tokens.
- Successful Q&A is loaded in increasing ordinal order, at most 20 pairs per batch. At most 20 pairs are kept verbatim, with a token budget of at most 1/4 of the input budget and no more than 16K.
- Q&A beyond that is folded into the rolling summary. The summary carries its historical source and context time; earlier assistant answers are not equivalent to new tool evidence, and the latest main snapshot takes precedence on conflict.
- When the main context is still too long, only the older messages in the copy are summarized, keeping at most 8K tokens of recent content; the cut point never separates a tool call from its result. An oversized single group goes into the summary as a whole.
- Summary input is split into UTF-8-safe chunks based on the actual remaining window, with a first output cap of 2048 tokens. On an empty summary, truncation, or an overlong summary, it automatically retries once with the original material: the output budget is raised to 8192 tokens and the body is required to be condensed to within 600 tokens. Chunking reserves the output and prompt space needed for the retry in advance; a failed partial summary is never used as the next input. Tool calls and Provider errors fail immediately, and no non-conforming summary is ever written to the cache. A single side question makes at most 12 summary calls (including retries), subject to the same 120-second timeout; reaching the limit fails explicitly instead of looping forever.
- If the model's first response reports a context overflow and no text or tool calls have been produced yet, the request is reduced further and retried at most once; if the estimated size does not decrease, recovery stops immediately. Other model errors and partial streaming output do not trigger this recovery.
- All usage obtained, including summaries, failed attempts, and usage at cancellation, is accumulated onto the same side-question request. When the Provider returns no usage, only zero can be recorded; estimates are never passed off as actual usage.

## Persistence and UI

`side_question_sessions.memory` stores the summary of older Q&A, the ordinals it covers, and main-context summaries cached by snapshot identity. `side_question_requests.context_info` stores the preparation phase, the number of groups actually replayed, summary usage, and budget estimates.

A summary is only saved while the original request is still running and the clear version matches; clearing also clears the cache, so late writes cannot restore cleared data. A new snapshot does not reuse an old snapshot's summary. Summary fields are saved with the v3 task archive; when restoring an older v3 archive missing those fields, empty objects are filled in, and v1/v2 remain compatible.

POST first admits and returns the request; preparation and compaction run in the background without holding the admission lock or a database transaction. SSE/history show the preparing, organizing Q&A, compacting copy, and answering phases; a compaction failure is saved as that side request's failed terminal state. The frontend keeps the error and restores the failed question as a draft, without covering the input box with a floating notification; history polling no longer clears submission errors.

## 2026-11-11 summary failure investigation

The former "side-question summary incomplete, please retry" message conflated three different causes: an empty body, `max_tokens` / `length` truncation, and tool calls; any failing summary chunk blocked the actual answer. An overlong main snapshot also triggers summarization on the very first question, not only when the side history exceeds 20 pairs. A fixed 2048 tokens with no summary recovery meant a manual retry by the user could go down the same failure path again.

`Thinking=disabled` expresses request intent and cannot guarantee that every compatible endpoint stops reasoning. For example, the Chat Completions adapter in the current norma v0.4.3 still passes through the profile's `reasoning_effort`; reasoning can consume the output budget. The raised recovery budget accommodates this, while the summary body must still fit the existing 2200-token estimate cap. Final errors now distinguish output truncation (including budget and stop reason), no body, tool calls, and an overlong summary.

The failure mechanisms above were confirmed through code paths and simulated-Provider regression tests. The local test database has no side-question requests or corresponding model call records, so it cannot determine which category a user's field failure belongs to, nor quantify how often it occurs.

Validation for this change: `go test -race ./sidequestion -count=1` and the backend build pass; new cases cover recovery from an empty body, thinking only, both truncation causes, and an overlong summary, as well as UTF-8 multi-chunking, 32K/200K windows, cancellation, the shared call cap, usage on failure, and cache integrity. Under an isolated PostgreSQL, the side-question and archive-related db/server/agent tests ran: 33 tests and subtests passed with no skips. `TestSideTaskArchiveVersions` (with three subtests) and `TestSideTaskContextModelUnavailableIsDistinct` fail; rerunning with the starting commit `5860bf8`'s summary code and tests via a Go overlay gives the same failures and pass count, so they are pre-existing baseline issues. No real model was called and no service was deployed for this change.

## Validation record

- Replay of 19/20/21/50 groups, retention of old conclusions across 20 groups, summary cache reuse after restart: automated, passing.
- Very long non-English answers and code context, chunked request budget, tool pairing, unchanged snapshots, cache invalidation on new snapshots: automated, passing.
- Summary failure/cancellation/truncation/overlength/tool return, clear races, call cap, only one overflow recovery, and no retry on partial streams: automated, passing.
- Under an independent PostgreSQL: pagination, restart, v1/v2/v3 archives, archive restore of summary cache and budget metadata, older v3 missing new fields, 20 parent sessions sharing four concurrency slots: passing.
- Go candidate service build, frontend TypeScript check, Biome check of the modified components, and a Next.js production build in a separate directory: passing.
- The built-in browser, using a standalone UI fixture at 1280x720 and 390x844, verified the organizing phase, the summary scope hint, draft restoration after failure, no floating error notification, no horizontal overflow, and no console errors. The temporary fixture has been removed.
- Read-only replay of existing local Worker snapshots passed the new budget check; for example, Worker #3's 293085-character snapshot is no longer wrongly rejected by local character counting. No external model calls were made for this.
- A real conversation test in this change that would have sent a private Worker snapshot to Grok was rejected by the automatic approval review, was not executed, and does not count as passing.
- 2026-09-11 00:37: restarted the local backend at the user's request, reusing the original database, data directory, and login configuration. The running file's SHA-256 matches the candidate binary; `/api/health` returns OK for both the backend and the frontend proxy.

Validation commands (using only an isolated test database):

```sh
go test -race ./sidequestion ./db ./server -run 'TestSide|TestCheckpoint|TestSnapshot|TestBuildRequest|TestService|TestMainSide|TestTaskArchive' -count=1
go build ./cmd/artex
npx tsc --noEmit
npm run build -- --webpack
```

The frontend production build used a separate copy to avoid overwriting the `.next` of the current preview. The candidate service is at `/private/tmp/artex-btw-budget-candidate`, was copied to `/private/tmp/artex-btw-preview/artex` and started; the original binary is backed up in the same directory as `artex.before-context-budget`.
