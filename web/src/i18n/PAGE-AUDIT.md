# UI internationalization: page-by-page check

Updated: 2026-11-10. Scope: fixed UI text, labels, help text, validation and date display. AI prompts/output, report bodies, user data, commands and request/response content stay verbatim.

**Real browser clicks: all pending.** The current tooling forbids local browser use; the designated built-in browser is disabled as well. "Pass" below only means the real React components rendered automatically in Node; it does not mean browser layout, clicks or post-load data were verified.

English is the default language; the table's "language switching" column covers switching to Chinese and back.

| Page | Fixed UI code migrated | Initial English render and zh/en switching | Real clicks |
| --- | --- | --- | --- |
| Dashboard `/dashboard` | Done | Pass | Pending |
| Chat `/chat` | Done | Pass | Pending |
| Tasks `/function/tasks` | Done | Pass | Pending |
| Task detail `/function/tasks/detail` | Done | Initial loading state passes; all 11 sub-tabs render independently; includes empty and populated intelligence lists | Pending |
| Schedules `/function/schedules` | Done | Pass | Pending |
| Findings `/function/findings` | Done | Pass; the populated table is checked separately | Pending |
| Finding detail `/function/findings/detail` | Done | Initial loading state passes | Pending |
| Case detail `/function/findings/case` | Done | Initial loading state passes | Pending |
| Traffic `/function/traffic` | Done | Pass | Pending |
| Repeater `/function/repeater` | Done | Initial loading state, saved drafts and navigator render separately and pass | Pending |
| Tool executions `/function/commands` | Done | Pass | Pending |
| LLM recordings `/function/llm-records` | Done | Pass | Pending |
| Assets `/function/assets` | Done | Pass | Pending |
| Asset sync `/function/sync` | Done | Pass | Pending |
| Workspace `/function/workspace` | Done | Pass | Pending |
| LLM `/system/llm` | Done | Pass | Pending |
| Agents `/system/agents` | Done | Pass | Pending |
| Agent detail `/system/agents/detail` | Done | Pass | Pending |
| MCP `/system/mcp` | Done | Pass | Pending |
| Skills `/system/skills` | Done | Pass | Pending |
| Tools `/system/tools` | Done | Pass | Pending |
| Command interception `/system/intercept` | Done | Pass | Pending |
| Approval records `/system/intercept/approvals` | Done | Pass; includes bilingual side-question shortcuts and a check of the submitted question text | Pending |
| Asset interception `/system/intercept/assets` | Done | Pass | Pending |
| Logs `/system/logs` | Done | Pass | Pending |
| Notifications `/system/notify` | Done | Pass | Pending |
| Settings `/system/settings` | Done | Pass | Pending |

Task detail sub-tabs: Sessions, Overview, Exploration graph, Broadcast, Findings, Retests, Test assets, Asset coverage graph, Interception approvals, Report, Intelligence. Intelligence reuses the shared IntelligencePanel; checks were added for real demo-transport responses, list rendering with injected post-load state, and error-response messages. These checks do not represent real browser clicks.

The asset coverage graph also has lifecycle regression checks: using the real component's effects/callbacks and simulated G6 events, they cover the viewport init event firing before the first render, leaving during dynamic loading, leaving before the first render, and leaving during centering/reset. The viewport is only read after the current instance has rendered once; on exit, events are unbound first and references cleared. These checks do not include visual or interaction acceptance of the real canvas.

Gaps found and fixed by the automated render checks: severity options on the main Findings page, the in-task Findings tab and the in-task Retests tab were still displayed from Chinese constants; date helpers were hardcoded to Chinese; exploration graph edge labels were cached across switches; the Repeater default group kept its Chinese name; built-in Agent default names were Chinese. The underlying data was not rewritten.

Remaining acceptance: navigating every page, filtering, opening details, expanding rows, every create/edit/export/delete confirmation dialog, language persistence after reload, narrow screens and long English text; this needs browser automation. Backend business errors/system events, fixed column names in CSV/Markdown exports and default notification bodies still need coverage. Log bodies stay as originally recorded; only the log page controls are translated.
