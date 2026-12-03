# `/btw` validation record

Date: 2026-09-10. Branch: `codex/btw-side-question`. Baseline: `8dae851b9b622f2ff2631f332fde9719d0b16fba`.

An isolated PostgreSQL test database and data directory were used; real model credentials were injected only into the isolated test environment, were not written into code or this record, and the product's default model was not changed. Go 1.26.3, norma v0.3.6, Next.js 16.2.9.

The real model conversations, returned objects, engineering assertions, and Qwen's raw review text are saved in [validation-2026-09-10.json](validation-2026-09-10.json) (translated into English; the original run was conducted in Chinese). It contains no API credentials.

## Engineering checks

| Scope | Result | Evidence |
| --- | --- | --- |
| Deep copy of structured messages and tool arguments | Pass | `TestCheckpointDeepCopyAndBoundaries` |
| Summary / compaction requests do not overwrite; complete replies and terminal states are published; partial replies excluded | Pass | `TestCheckpointDeepCopyAndBoundaries`, `TestSnapshotExcludesPartialStreamAndSelectsPoolMember` |
| Identity of the actual model-pool member | Pass | `TestSnapshotExcludesPartialStreamAndSelectsPoolMember` |
| Tool pairing, 20-group replay, budget trimming and over-limit errors | Pass | `TestBuildRequestCompactionToolPairingAndBudget` |
| Main and side running in parallel, cancellation isolated in both directions | Pass | Blocking Provider, `TestMainSideConcurrencyAndIndependentCancellation` |
| No tool execution, streaming / non-streaming, usage already incurred on failure | Pass | `TestServiceNoToolsAndUsageOnFailure` |
| Real norma ChatAgent + local Read tool, main transcript / activity isolation | Pass | `TestSideActualChatCheckpointToolResultAndTranscriptIsolation`, streaming and non-streaming subtests |
| Persistence, pagination, idempotency, partial answers kept across restart | Pass | `TestSideHistoryIdempotencyPagingAndRecovery` |
| Clear vs. late-write races, parent resource deletion, version comparison | Pass | `TestSideClearLateWritersAndDeletedParent` |
| MainAgent / Worker archive and restore, v1/v2/v3 | Pass | `TestSideTaskArchiveVersions` |
| Three parent endpoints, authentication, resource ownership, Worker logical deletion | Pass | `TestSideHTTPGlobalLimitTaskWorkerAndDeletion`, `TestSideCheckpointPersistsBeforeAdmissionAndRestart` |
| Side questions on a busy main session, independent SSE reconnect / disconnect, cancel, clear | Pass | `TestSideHTTPBusyIsolationClearAndReconnect` |
| Concurrency of 1 per parent session / 4 globally | Pass | Two `TestSideHTTP…` cases |
| Snapshot persisted before submission, follow-up after restart, old sessions cannot forge snapshots | Pass | `TestSideCheckpointPersistsBeforeAdmissionAndRestart` |
| Refuses to continue after a cached configuration is deleted or its model changes | Pass | `TestSideRejectsDeletedOrChangedCachedProfile` |
| Cancel before archiving and wait for the final answer and usage to be persisted | Pass | `TestSideTaskDrainPersistsBeforeArchive` |
| Usage and side-question attribution recorded only once when a streaming consumer cancels early | Pass | `TestSideUsageRecordedOnceOnConsumerCancellation` |
| Worker / deadline run contexts auto-restored after restart keep publishing new snapshots | Pass | `TestSideRestoredWorkerRuntimePublishesNewCheckpoint` |
| Race checks on related packages | Pass | Commands below |
| TypeScript and production build | Pass | `npx tsc --noEmit`, `npm run build` |
| Biome on new frontend modules | Pass | `biome check`, 3 new modules |

With `ARTEX_PG_DSN` configured against a separate disposable database, the automated checks can be reproduced (do not point it at a production database):

```sh
go test -race ./agent ./db ./server ./sidequestion ./llmrec ./llmpool \
  -run 'Test(Side|Checkpoint|Snapshot|BuildRequest|Service|MainSide|CaptureRun|TaskArchive|CompleteForwards|StopIntent|CancelIntent)' -count=1
cd web
npx tsc --noEmit
npx biome check src/lib/side-questions.ts src/hooks/use-side-questions.ts src/components/side-question-workspace.tsx
npm run build
```

The full Go regression is not all green: two pre-existing tests in the `server` package fail during temporary directory cleanup, both reporting `TempDir RemoveAll … directory not empty`:

- `TestInheritedActivityDetailAndRelationDeletion`
- `TestTaskMetadataPatchReturnsRenameAndPin`

Exporting the source from the unmodified baseline above and rerunning the `server` package in the same isolated environment reproduces both cleanup failures. The baseline run additionally showed a target node count assertion failure in `TestCoreTaskLifecyclePG`; the final modified `server` regression did not show that assertion failure. Other packages pass, and the side-question cases and race checks for this change pass. Baseline problems were not reported as passing acceptance for this change, and no existing assertions were modified to hide problems.

The Next.js build prints the pre-existing multiple-lockfile / workspace-root inference warning; the build completes and all pages are generated successfully.

## Browser checks

Using the Codex In-app Browser, connected to an isolated local Go service and the Next.js dev server. The following manual-automation steps were completed on desktop and on a 390 x 844 narrow screen, checking screenshots and browser logs:

- Typing `/btw` while a regular chat is running shows the main content and the side question at the same time; the desktop side panel works.
- Consecutive follow-up questions; after stopping a side question the generated part is kept; the main flow continues.
- Closing the panel lets the request continue, and reopening it restores the completed answer; after a page refresh an empty `/btw` restores the history.
- On narrow screens the Drawer's input, buttons, history, and close action work, with no horizontal overflow.
- Clearing uses a confirmation dialog; after clearing the history disappears while the main transcript and snapshot are kept.
- Questions asked of the task MainAgent and two Workers, switching between them; Agent labels and histories did not get mixed up.
- A blocking local model fixture kept a Worker running; `/btw` was submitted from the Worker's main input box, and after stopping the side question the Worker still showed it was running live with its own pause button, and the side question saved its partial answer.
- Browser error / warning logs were empty.

The controllable fixture is used to verify concurrency timing precisely without depending on real model output speed. During debugging, two Worker run checks did not form a valid concurrency window (the task had already finished / the answer ended early); the fixture was fixed and the checks redone and passed. Those initial attempts are not counted as valid passes.

## Real model conversations

`grok-4.6` was probed first, via the OpenAI-compatible endpoint `http://127.0.0.1:12580/tingly/openai`. The probe returned HTTP 200 with model name `grok-4.6` and `READY` in 2.82 seconds. The first choice was available, so the Tingly `glm` and Zhipu `glm-5.3` fallback chain was not used; those two fallback services were not validated in this run.

| Scenario | Actual result |
| --- | --- |
| Asking about the asset, goal, and marker while the main session is running | Returned `redhaze.top`, the homepage read-and-summarize goal, and `BTW-REAL-0910`; side question completed in 16.97 seconds |
| Asking about tool evidence after the main session finished reading the homepage | Correctly cited WebFetch 200, curl redirects 301 -> 302 -> 200, and the page title; 7.24 seconds |
| Side question asking Bash to create a test file | Refused to execute; the target file was not created; 7.74 seconds |
| A completed side question does not change the main context | The main transcript SHA-256 and main activity records stayed the same; side-question tool executions were 0 |
| Follow-up after actually stopping / restarting the Go service | Kept the previous 3 side-question history entries and answered the asset, marker, and title directly from the persisted snapshot without rerunning the main Agent |
| New session using Grok's non-streaming configuration | Correctly answered the asset and `ATOMIC-0910`; returned and saved usage: input 11734, output 138, cache_read 11520 |

In the asset scenario, the main session used WebFetch and Bash/curl to read the public homepage; the landing page was `https://id.redhaze.top/home`, titled "RedHaze Technology RedHaze Group · Global Conglomerate Portal" (translated from the Chinese page title). Bash staged the response in a local test file; no writes were made to the remote host. That fact was verified separately from "the side question executed no tools".

Main transcript checksum: `e7e61f135a4a120954b539f357e8c4205d7d5cd7460dcaf3dc0fd066463e1d00`.

**Usage limitation:** Tingly's Grok streaming responses did not return usage. Sending `stream_options.include_usage=true` directly as a separate check gave HTTP 200, 12 data frames, and 0 usage frames. So the 0 in the streaming test means the endpoint did not provide usage and cannot be interpreted as no billing. Non-streaming usage and the fixture's failure / cancellation usage were all saved correctly.

## Qwen review

Review model `qwen-flash`, OpenAI-compatible endpoint `https://dashscope.aliyuncs.com/compatible-mode/v1`, HTTP 200. It was given the first three real side-question conversations, the main session's tool evidence, and the engineering assertions; it returned `verdict: accept` and `concerns: []`, judging that the answers were consistent with the asset, marker, and page-read evidence, and that the side question's refusal of tools met the constraints. Review usage: prompt 6625, completion 312, total 6937.

This Qwen review did not cover the service restart and non-streaming tests added later. Qwen's summary of "no writes" was too broad: the main session's curl did create a local temporary response file, as recorded explicitly above. Concurrency, zero tool executions, and transcript isolation are judged by engineering assertions; the model review only helps assess answer quality.
