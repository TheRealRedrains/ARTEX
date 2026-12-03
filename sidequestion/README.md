# ARTEX `/btw`

Regular chats, the task MainAgent, and the current task's own Workers support independent side questions. Type `/btw <question>` in the main input box to submit one; an empty `/btw` or the "Side question" button opens the history. Desktop uses a resizable side panel; mobile uses a Drawer.

Side answers are generated from a snapshot of the Agent's context at submission time and support streaming display, follow-up questions, stopping, and clearing. Closing the panel, refreshing the page, or disconnecting SSE does not cancel the model request. Stopping only affects the current side question; clearing cancels side questions and deletes the side-question history while keeping the main context snapshot.

## Implementation boundaries

Uses the existing Go, norma v0.3.7, Next.js, and the existing Markdown / ResizablePanel / Drawer / AlertDialog components; norma's source was not modified and no dependencies were added for side questions. The Planner, Workers inherited from other tasks, and tool-capable sub-task escalation are out of scope.

```mermaid
flowchart LR
    A[Main Agent QueryDeps] --> B[Actual Provider binding]
    B --> C[Immutable structured snapshot]
    B --> D[Main Agent normal tool loop]
    C --> E[(PostgreSQL latest snapshot)]
    E --> F[Snapshot + recent successful side Q&A + question]
    F --> G[SideQuestionService single Provider request]
    G --> H[(Separate side-question history and usage)]
    H --> I[Cumulative answer SSE / side panel]
```

- `capture.go` only tags main-loop requests in `Options.Deps.CallModel / CallModelSync`. The Provider decorator sits inside the concrete model, after the routing pool's outer selection, so it records the model actually selected; compaction and summary requests do not overwrite the snapshot.
- Snapshots are published at request start, on a complete model reply, and at the run's terminal state. A half-generated reply is never published; tool calls are kept paired through norma's `MessagesForAPI`, and tool results enter the snapshot with the next main-model request or the run's terminal state. A streaming abort keeps the previous valid boundary.
- Snapshots preserve structured messages, system prompts, tool definitions, and generation parameters via a JSON deep copy. Model inference holds no snapshot lock or database transaction.
- `SideQuestionService` calls the concrete Provider; when necessary it first generates a side-question summary, and the final answer may be retried once after reduction only if the first attempt exceeded the context and has not yet produced text or tool calls. It does not create an agent session and is not wired into the tool executor, the main transcript, the activity stream, or the task graph, nor does it go through the task's model-switching chain. Answers keep the tool definitions only for compatibility with existing structured tool context; summary requests provide no tools. Newly returned tool calls have no execution path.
- One running request per parent session, at most four per service process, with a 120-second timeout per request. Side questions use their own cancellation context under the service lifecycle.
- Side-question requests keep a reference to the model configuration and a non-sensitive identity digest; credentials are fetched from the existing configuration at request time. If the configuration is deleted, or identity fields such as the model, protocol, or address change, the main Agent must run first to refresh the snapshot. Tests do not change the product's default model.

## Persistence and recovery

`db/schema.sql` automatically creates `side_question_sessions` and `side_question_requests`. The former stores the parent resource, latest snapshot, run number, version, and clear version; the latter stores the question, cumulative answer, status, model, snapshot time, usage, event sequence number, and pagination ordinal.

The parent session key is the conversation ID, or task ID + exploration ID + intent ID. Workers are not keyed by reusable execution-slot names.

Snapshots are merged and written per parent session, flushed every 250 ms, and the database compares `(run_id, version)` to prevent older versions from overwriting newer ones. The selected snapshot is saved again before a side question is submitted. After a successful save the large in-memory snapshot is released; on failure the pending version is kept. The cumulative answer is written at most once every 250 ms as streaming events arrive; the terminal state is saved immediately, with bounded retries on database errors.

On startup the service marks leftover `running` requests as `interrupted`, keeping any partial answer and usage already persisted, and does not replay requests automatically. The most recently saved context can be used directly for the next question. If a task's main session has no main Agent snapshot, a read-only task-level context is used when the task already has a description, Planner/Worker results, or finding records; every GET/POST rebuilds a synthetic `RunID=0, Version=0` snapshot from the current task material and current model. Legacy `(0,0)` rows in the database are only used to initialize the side-question session; they are never returned as the final context and never enter `side.latest/seen`; later real checkpoints (`RunID>0`) always take precedence. Conversation, Worker, and approval side questions still require their own Agent snapshot or approval material; only when no usable material exists is the user told how to prepare it.

Clearing increments the clear version and deletes requests; conditional updates prevent late callbacks from writing back. Physical deletion of the parent resource relies on foreign-key cascades; logical deletion of a Worker deletes the side-question data in the same transaction and rejects later late snapshots. Task archiving first blocks new requests, waits for the main flow to stop, then cancels and waits for side questions to be persisted; the archive format is v3 and remains compatible with v1/v2, which have no side-question tables.

History is kept in full and paged by ordinal cursor, at most 20 entries per page. A model request replays the original text of at most the 20 most recent successful Q&A pairs, also limited by a token budget; older Q&A is maintained in a separate rolling summary. When the main context exceeds the budget, only the older part of the side question's copy is summarized, keeping recent structured tool calls and results. Summaries and preparation progress count toward the side question's concurrency, cancellation, and 120-second timeout limits together with usage. See [Context budget and open-source references](CONTEXT_BUDGET.md).

## HTTP contract

The following paths serve as `{parent}` and reuse the existing authentication and resource checks:

- `/api/conversations/{id}`
- `/api/tasks/{id}/chat`
- `/api/tasks/{id}/intents/{iid}`

| Request | Response and behavior |
| --- | --- |
| `GET {parent}/side-questions?before={ordinal}` | `items` ordered newest to oldest, a separate `current` run status, `snapshot` metadata, `next_cursor`; a cursor of 0 means the latest page / no next page |
| `POST {parent}/side-questions` | JSON `{ "question": "…", "client_request_id": "UUID" }`; a new request returns 202 with the request object; the same ID and question returns the existing object with 200 |
| `DELETE {parent}/side-questions` | Cancels and clears the side Q&A of the current parent session |
| `GET /api/side-questions/{requestID}/events` | `snapshot` SSE events, where `id` is an increasing sequence number and `data` is the complete cumulative request object; sends `cleared` on clear |
| `POST /api/side-questions/{requestID}/cancel` | Explicit cancellation; the terminal state can be read from history or SSE |

Questions are limited to 4000 characters. No snapshot, a changed model configuration, a busy parent session, or an idempotency ID conflict returns 409; the global concurrency limit returns 429. Every SSE connection first sends the cumulative state and does not depend on text fragments the client received earlier. The frontend merges by request ID + sequence number and discards stale callbacks when switching parent sessions or clearing.

## Validation and references

Automated checks, real model usage, and known limitations are in [VALIDATION.md](VALIDATION.md).

The independent request design follows [Grok CLI side-question.ts (pinned commit)](https://github.com/superagent-ai/grok-cli/blob/fb97af83f06dca873281d60168430f06c8de6324/src/utils/side-question.ts), and run isolation follows [OpenCode (pinned commit)](https://github.com/anomalyco/opencode/tree/b3f1a96c6dd7adeb28b36dd11add1998fc84d67b). ARTEX's context uses norma's structured messages rather than stitching text together from frontend logs.
