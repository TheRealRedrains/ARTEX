# Internationalization: integration status

Built on i18next + react-i18next, keeping the Next static export and the existing URLs. The Go server keeps serving the same static files.

Scope update (2026-11-10): at the user's request, AI output and prompts are out of scope for internationalization. Work continues on the UI, non-AI system text, built-in display descriptions, fixed export text and notifications; model output and prompts are not modified.

## Integrated

- Login, setup, terms of use, account actions, sidebar navigation, page search, theme and layout controls.
- Language selection before login and in the top-right of the global top bar; the browser remembers the choice, syncs it across tabs, and updates the page lang/title/description.
- Common statuses, pagination, date/time controls and helper text in some base components.
- Bilingual search aliases and display names for the nine `@` mention kinds. New text uses stable kinds such as `@[finding#123 Name]`; the frontend and backend keep recognizing the legacy Chinese format.
- Auth and HTTP Basic Auth endpoints add `code`/`params` and keep the old `error` field; the frontend falls back to the original error message for unknown error codes.
- Fixed UI text for every settings category and its search, version and updates, access verification, proxy pool, egress IP, runtime switches and keyboard shortcuts; settings search accepts both languages. The proxy egress warning adds a structured code and stays compatible with the old warning string.
- Dashboard fixed titles, legends, stat labels, empty states and relative times; conversation list, create/delete/rename/pin, input area, attachment actions, fixed labels in execution records, side questions, the Todo panel and approval focus hints.
- Schedules page list, create/edit forms, dates/time zones, run timeline, bulk actions and the name/notes editors; known backend messages and stored system history text are converted to the active language at display time.
- Task list, task creation, category management, concurrency settings, archive/restore/delete confirmations, task template controls, the LLM profile chain and the task-level asset rule editor. AI descriptions, goals, template bodies and the upload manifest protocol stay verbatim.
- Notifications page forms for all six channel types, global settings, filter summaries, delivery list, statuses and times, common validation errors and demo-mode hints; webhook template syntax and third-party responses stay verbatim.
- English singular/plural forms for counts; switching language does not reload settings forms, and expanded execution records show labels in the new language while raw commands and output stay verbatim.

English is the default language. The static HTML and the first client render use English; after mount the app reads `localStorage.artex_locale`, and Chinese is used only when that value is explicitly Chinese (`zh*`). Users who saved a Chinese preference may briefly see English on reload.

## Page coverage (2026-11-10 round)

All 27 main page entries and the 11 task detail tabs (including Intelligence) have fixed UI text integrated; see the [page-by-page checklist](./PAGE-AUDIT.md). The four Findings list views, finding/case details, retests, evidence and export options; Assets, Traffic, Repeater, Tool executions, LLM recordings, Sync and Workspace; and the labels of the Agent/MCP/Skill/Tool/LLM editors, command/asset interception, approval records and system logs have been migrated as well.

About 2,000 paired UI resources were added in `screen-catalog.json`. `useUITranslation()` returns `ui`, which follows the render language, and `liveUI` for stable polling/request callbacks. Date display, exploration graph edge labels, asset graph text, and built-in Agent default names and descriptions also follow the language. User-edited Agent names/descriptions stay verbatim.

Known fixed validation errors and the Repeater default group are converted only at the display boundary; request bodies and protocols are not translated. Other system events and business errors returned by the backend, fixed titles/column names in exported files and default notification bodies still need coverage, so the whole site cannot yet be claimed as fully internationalized.

The browser automation tool twice returned `Local browser use is disabled in Work settings` (including for the designated built-in browser). As a result, real page-by-page clicking, opening every dialog, full acceptance after data loads, narrow screens and long English layouts were not completed in this round. The automated render tests check initial pages, task tabs, a populated findings table and the Repeater; they do not replace real browser acceptance.

## Development conventions

- Register both languages in `messages.ts` (or one of its split modules). In components, call `t` from `useTranslation()` or `useLiveTranslation()`, and derive navigation, statuses and options dynamically instead of caching translations at module level. `t` keeps a language-dependent function identity so it works with the React Compiler; only lifecycle callbacks use the stable `liveT`, so a language change does not reload form data.
- Keep object IDs, enums, API fields, tool keys, DSLs and mention kinds stable. User names, notes, custom templates, historical reports, requests/responses and raw command output stay verbatim.
- Use `useDateLocale()` for displayed dates; stored dates, API formats and time zone semantics stay unchanged. Count text uses `count` and plural resources.
- Server messages that the UI recognizes (`*-runtime.ts`, `fixed-ui-text.ts`, `agent-display.ts`) are matched in both their legacy Chinese form and the English catalog text, so English and Chinese servers and stored history all display in the active language.
- Approval explanations were historically parsed by `intercept/prompt.go` from fixed Chinese phrases; only fixed UI labels are translated. Legacy conventions such as the `[模型]` (model) prefix, the manual approval source, the default "新对话" (new conversation) title and the "超过" (exceeds) truncation check must stay compatible while display text is migrated. Execution records use stable `command`/`output` kinds instead of the old `label === "命令"` check, so English labels do not affect command extraction.
- The UI language does not change the AI output language; AI output and prompts are out of scope.

## Checks

From the `web` directory run `npm run test:i18n`, `node --test src/lib/api-*.test.cjs`, `npx tsc --noEmit --incremental false` and `npm run build:static`.

From the repository root run `go test ./server -run 'TestBasicAuth|TestEgress|TestChatMention|TestValidatePassword|TestProductError|TestPasswordValidationCodes' -count=1`.

Still to check manually in a browser: language switching on the login/setup pages, navigation search, persistence across reloads and tabs, the nine mention kinds and legacy Chinese drafts, and sidebar collapse and mobile layout. The current automated checks do not cover these real browser interactions. `screen-pages.test.cjs` covers the initial English render of every main page, round-trip zh/en switching, task detail tabs, a populated findings table and the Repeater, the existence of fixed text resources and preservation of user content.

2026-11-10 additional checks: the migrated Schedules, Tasks and Notifications pages gained checks for hardcoded text and missing resource keys, covering schedule windows/stored system history messages, task archive and cleanup summaries, notification fields and webhook template syntax. Browser automation is currently unavailable, so real clicking and narrow-screen visual acceptance are not done.

Local demo additions: schedules support create, editing the name/notes, pause/enable, delete and the timeline; schedules attached when creating a task are saved too. Demo task aliases map to the numeric IDs used by schedules via numeric_id, avoiding NaN on selection. Demo state is kept only in the in-memory runtime; no real scheduled runs are executed.
