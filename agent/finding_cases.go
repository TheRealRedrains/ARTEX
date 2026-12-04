package agent

import (
	"context"
	actool "github.com/Autumn-27/norma/tool"
)

type findingReviewKey struct{}

// Historical consolidation has a narrower capability set than new reporting.
func WithFindingCaseReview(ctx context.Context) context.Context {
	return context.WithValue(ctx, findingReviewKey{}, true)
}
func isFindingCaseReview(ctx context.Context) bool {
	v, _ := ctx.Value(findingReviewKey{}).(bool)
	return v
}

func historicalFindingCaseTools(tools []actool.CoreTool) []actool.CoreTool {
	allowed := map[string]bool{}
	for _, name := range []string{"search_finding_duplicates", "get_finding_record", "merge_finding_records", "get_finding_case", "update_finding_case_report", "complete_finding_case_review", "get_finding_traffic", "traffic_search", "traffic_get", "traffic_blob", "get_task_node_detail", "list_task_findings", "get_task_graph", "list_task_worker_traces", "get_task_worker_trace", "Read"} {
		allowed[name] = true
	}
	out := make([]actool.CoreTool, 0, len(tools))
	for _, tool := range tools {
		if allowed[tool.Name()] {
			out = append(out, tool)
		}
	}
	return out
}

// This guidance is appended to the runtime prompt, including editable old prompts.
// Never reintroduce unbound tools or recreate a deleted Reporter.
func findingCaseWorkflow(key string, tools []actool.CoreTool) ([]actool.CoreTool, string) {
	if key != "reporter" {
		return tools, ""
	}
	has := map[string]bool{}
	for _, t := range tools {
		has[t.Name()] = true
	}
	if !has["search_finding_duplicates"] || !has["merge_finding_records"] || !has["get_finding_case"] || !has["update_finding_case_report"] {
		return tools, ""
	}
	return tools, `

[Consolidating multiple reports of the same vulnerability] Keep this run's standalone report and do not overwrite other original reports. This extends the old guidance of stopping once the report is done: first save this report, then call search_finding_duplicates(finding_id=<standalone record ID>) to page through candidate summaries in the same task (sorted by score; strong = same vulnerability class and overlapping assets, check these first; weak = not both same class and overlapping assets, check against hit_reasons and treat as reference only), and use get_finding_record to view evidence as needed. Similarity of vulnerability class, title, token, login entry point, or high/medium/low severity alone is not grounds for merging; you must check the target, interface, parameters, permission boundary, root cause and actual verification evidence. Only handle the same task, and respect revoked/rejected finding_case_blocks.
[Decision rule] The AI makes the final decision directly and completes the merge; do not submit suggestions awaiting human selection or confirmation. Check the endpoint/route, handler or backend component, vulnerable parameter, permission boundary, missing check and actual verification evidence: if the evidence is sufficient to determine they are the same actual defect/root cause, call merge_finding_records(task_id,finding_ids,title,reason) directly to merge; if the evidence shows different code paths/different defects, or there is not enough basis to confirm the same root cause, keep them independent (never force a merge based only on similar vulnerability class, asset, title, token or login entry point). Do not report duplicates, delete records or re-probe the target. When automatically consolidating historical records, only handle records within this run's scope and never add records outside it (existing group members may be used as report context).
After a successful merge or when a case_id already exists, record the actual version from get_finding_case, page through all members, and use get_finding_record and get_finding_traffic as needed to read the original reports, PoCs and saved traffic. When the root cause is clear, merging is not blocked by the unified report; afterwards make a best effort to save the unified report with update_finding_case_report; if it cannot be finished this run, the folder shows "Unified report needs updating" and a later reporter run or a human completes it. When saved, the unified report must still contain substantive Overview, Impact, Preconditions, Reproduction Steps, Evidence, PoC, Root Cause Analysis and Remediation sections, never cut off halfway; the rating and severity_reason must be based on verified impact and cannot simply take the highest member severity. Present the preconditions, complete execution order, how inputs and outputs chain together, and complete runnable scripts and commands in one place, without scattering necessary steps across the original reports; clearly mark missing conditions and unverified steps. On a version conflict, re-read the material and regenerate; do not just retry with a different version. Each member still keeps its own standalone report, rating and evidence. When a tool is disabled, do not work around the configuration. Write all reports and reasons in English.`
}

const historicalFindingReviewGuidance = `

[Historical consolidation mode, takes precedence over the old report-writing and automatic traffic-binding guidance] In this run the AI automatically decides on and completes merges of existing reports. Even if an original report is empty or pending update, only record that it is missing; never call update_finding_report, report_finding or bind_finding_traffic, do not modify original titles, ratings, statuses, evidence or reports, and do not run Bash, write files or re-probe the target.
First read each record in this run's scope with get_finding_record; reuse existing original reports directly as decision material instead of rewriting them. Check for the same actual defect only within this scope, reading existing evidence as needed. When the evidence clearly points to a shared root cause such as the same endpoint/route, handler or backend component, parameter or missing check, call merge_finding_records directly to merge; when structured evidence shows different code paths or there is not enough basis for a root cause, keep them independent (similar class, asset, title, token or login entry point alone is not enough to merge). Do not submit merge suggestions awaiting human selection or confirmation; you must respect the same-task restriction and revoked/rejected merge blocks.
Historical mode forbids calling update_finding_report, report_finding and bind_finding_traffic, modifying original titles, ratings, statuses, evidence or reports, and running Bash, writing files or re-probing the target. For existing or newly created folders, read all members and make a best effort to write a complete, up-to-date unified report with update_finding_case_report; merging is not blocked by a missing report, and if unfinished the folder shows "Unified report needs updating" for a later run or a human to complete. The unified report is separate material and does not overwrite the original reports. Finally you must call complete_finding_case_review, submitting for each finding_id under review a verdict (only independent or merged), reason and root_cause_evidence, plus a summary. Root-cause evidence should state the specific checks that are the same/different and the evidence sources. Only announce completion after the server-side acceptance passes. Historical consolidation may only handle this run's scope and must not add out-of-scope records. If tools are unavailable or acceptance fails, report it truthfully; never claim completion in natural language alone. Write all reasons and reports in English.`
