package agent

import (
	"strings"

	"github.com/Autumn-27/norma/harness"
)

// Wrap-up prompt (settlement prompt): when an agent is stopped because it ran out of
// steps (MaxTurns) or timed out (run_seconds/MaxDuration), the SDK's settlement phase
// injects this prompt so the agent first persists anything it identified but has not
// written back yet, then outputs a one-sentence summary, instead of ending half-done.
//
// Each agent's wrap-up prompt can be overridden in the admin console (stored in
// agents.wrapup_prompt); when empty, the built-in default here is used. Only the
// prompt text is editable; which tools are disabled and the wrap-up phase's own turn
// budget are fixed policy in code.

// WrapupOverride, if set, returns the stored wrap-up prompt for an agent key and
// whether a non-empty one exists. Wired by the server to the agents table (like
// PromptOverride for system prompts). nil / empty → the built-in default is used.
var WrapupOverride func(agentKey string) (string, bool)

// WrapupMaxTurnsOverride, if set, returns the admin-configured turn budget for the
// wrap-up phase of an agent and whether a positive one exists. Wired to the agents
// table. nil / ≤0 → the built-in per-agent default (wrapupTurnDefaults) is used.
var WrapupMaxTurnsOverride func(agentKey string) (int, bool)

// Built-in default wrap-up prompts, keyed by agent key. The worker reuses the
// historically hard-coded settleWrapUpPrompt (defined in worker.go); planner and
// mainagent each have their own; anything else (custom agents) uses the generic fallback.
var wrapupDefaults = map[string]string{
	"worker":    settleWrapUpPrompt,
	"planner":   plannerWrapUpDefault,
	"mainagent": mainAgentWrapUpDefault,
}

// wrapupTurnDefaults: built-in default turn budget for each agent's own wrap-up phase
// (overridable from the admin console with a value > 0). All get 10 turns so the
// wrap-up has enough steps to persist results. Unlisted agents use genericWrapupTurns.
var wrapupTurnDefaults = map[string]int{
	"worker":    10,
	"planner":   10,
	"mainagent": 10,
}

const genericWrapupTurns = 10

const plannerWrapUpDefault = "You are about to run out of planning steps for this round. Note that only THIS round is ending: the system will wake you again to keep planning as the situation changes; the task is not over and you do not need to close out the whole plan here. Put the conclusions you have already worked out this round into action so the round is not wasted, but do NOT invent intents just to wrap up (zero intents this round is a perfectly normal result): (1) if you have identified exploration directions that should be dispatched NOW, submit them in a single batched add_intent call (do not hold back ones you have already thought through); (2) for goals already proven met by a finding or fact, call prove_goal to mark them met (do not miss any); (3) if you identified a sequential exploit chain that needs multiple steps, record it with TodoWrite so you can continue dispatching it on the next wake-up. When done, end the round directly; no summary text is needed."

const mainAgentWrapUpDefault = "You are about to run out of steps and this interaction is ending. Do not start any new exploration or operation. In **a single sentence of plain text on its own**, summarize for the user the current progress, key conclusions, and the suggested next step."

const genericWrapUpDefault = "You are about to be stopped because your budget is exhausted. First write back any completed results that have not been persisted yet, then in **a single sentence of plain text on its own** summarize what you did and the key conclusions you reached (this sentence is shown as the result of this run)."

// WrapupDefault returns the built-in default wrap-up prompt for an agent key —
// used by the admin UI as the "restore default" value and empty-field placeholder.
func WrapupDefault(agentKey string) string {
	if d, ok := wrapupDefaults[agentKey]; ok {
		return d
	}
	return genericWrapUpDefault
}

// WrapupTurnsDefault returns the built-in wrap-up turn budget for an agent key —
// used by the admin UI as the "0 = default N" hint.
func WrapupTurnsDefault(agentKey string) int {
	if n, ok := wrapupTurnDefaults[agentKey]; ok {
		return n
	}
	return genericWrapupTurns
}

// resolveWrapup returns the effective wrap-up prompt: the DB override (if set and
// non-empty) over the built-in default.
func resolveWrapup(agentKey string) string {
	if WrapupOverride != nil {
		if t, ok := WrapupOverride(agentKey); ok && strings.TrimSpace(t) != "" {
			return t
		}
	}
	return WrapupDefault(agentKey)
}

// resolveWrapupTurns returns the effective wrap-up turn budget: a positive DB
// override over the built-in per-agent default.
func resolveWrapupTurns(agentKey string) int {
	if WrapupMaxTurnsOverride != nil {
		if v, ok := WrapupMaxTurnsOverride(agentKey); ok && v > 0 {
			return v
		}
	}
	return WrapupTurnsDefault(agentKey)
}

// wrapupSettlement builds the settlement config for an agent's run. Prompt and the
// turn budget are admin-editable per agent; disabled tools are code-owned policy so
// a user can't edit away the "stop probing" guardrail. Resolved fresh each run
// (reads DB live), so edits apply on the next run without a restart.
func wrapupSettlement(agentKey string, disabledTools []string) *harness.Settlement {
	return &harness.Settlement{
		Prompt:        resolveWrapup(agentKey),
		DisabledTools: disabledTools,
		MaxTurns:      resolveWrapupTurns(agentKey),
	}
}

// ---------- Task-level timeout wrap-up prompts (see the task-level timeout and wrap-up design doc in docs/) ----------
//
// These are a SEPARATE set from the per-run wrap-up prompts: per-run means "the budget
// for this one run is used up"; task timeout means "the whole task has hit its deadline
// and is about to end". Their meaning is often opposite (especially for the planner:
// per-run says "don't stop, keep planning", task timeout says "time is up, stop planning
// and make the final determination"). Only configured for worker/planner.

// WrapupTaskTimeoutOverride / ...TurnsOverride: DB overrides for the task-timeout
// wrap-up prompt and turn budget (wired to agents.task_timeout_wrapup_prompt /
// _max_turns, worker/planner only).
var (
	WrapupTaskTimeoutOverride      func(agentKey string) (string, bool)
	WrapupTaskTimeoutTurnsOverride func(agentKey string) (int, bool)
)

var taskTimeoutWrapupDefaults = map[string]string{
	"worker":  workerTaskTimeoutDefault,
	"planner": plannerTaskTimeoutDefault,
}

const workerTaskTimeoutDefault = "**The whole task has reached its timeout limit and is about to end** (not your budget for this run: the entire exploration is out of time). This is your last chance: (1) persist ALL content you have identified but not yet written back: new assets via insert_assets, exploration conclusions/facts via record_fact, confirmed vulnerabilities via report_finding; (2) do not start any new commands or probes; (3) **finally, in a single sentence of plain text on its own**, summarize your key conclusions on this intent."

const plannerTaskTimeoutDefault = "**The whole task has reached its timeout limit and is about to end** (not just this round: the entire task is terminating). Based on ALL current facts and findings, make the final goal determination: for goals proven met by evidence, call prove_goal to mark them met (do not miss any). **Do not generate any new intents** (intents dispatched now will not be executed). Once the determination is done, stop; no summary text is needed."

// TaskTimeoutWrapupDefault returns an agent's built-in default task-timeout wrap-up
// prompt (used by the admin UI as placeholder / restore-default value).
func TaskTimeoutWrapupDefault(agentKey string) string {
	return taskTimeoutWrapupDefaults[agentKey] // not configured (mainagent/chat): returns empty string
}

// resolveTaskTimeoutWrapup: DB override (non-empty) > built-in default. An empty string
// means the agent has no task-timeout prompt (not worker/planner), and the caller should
// fall back to the per-run prompt.
func resolveTaskTimeoutWrapup(agentKey string) string {
	if WrapupTaskTimeoutOverride != nil {
		if t, ok := WrapupTaskTimeoutOverride(agentKey); ok && strings.TrimSpace(t) != "" {
			return t
		}
	}
	return TaskTimeoutWrapupDefault(agentKey)
}

func resolveTaskTimeoutTurns(agentKey string) int {
	if WrapupTaskTimeoutTurnsOverride != nil {
		if v, ok := WrapupTaskTimeoutTurnsOverride(agentKey); ok && v > 0 {
			return v
		}
	}
	return resolveWrapupTurns(agentKey) // defaults to the per-run turn budget
}

// wrapupSettlementForTask builds settlement for a worker/planner run that is aware
// of the task deadline. See §5 of the design doc:
//   - clamped=true  → this run is clamped by the task deadline: wrap-up due to Timeout
//     means the task is out of time → task-timeout prompt; wrap-up due to MaxTurns means
//     steps ran out inside the clamped window with minutes left → fall back to per-run prompt.
//   - clamped=false → the task has plenty of time: both reasons use the per-run prompt
//     (i.e. degenerates to wrapupSettlement).
//
// The harness's PromptByReason picks by the ACTUAL reason at wrap-up time, so there is
// no mismatch from choosing at build time.
func wrapupSettlementForTask(agentKey string, disabledTools []string, clamped bool) *harness.Settlement {
	perRun := resolveWrapup(agentKey)
	st := &harness.Settlement{
		Prompt:        perRun, // fallback (also the value for both reasons when not clamped)
		DisabledTools: disabledTools,
		MaxTurns:      resolveWrapupTurns(agentKey),
	}
	if clamped {
		if tt := resolveTaskTimeoutWrapup(agentKey); tt != "" {
			st.PromptByReason = map[harness.TerminalReason]string{
				harness.ReasonTimeout:  tt,     // task deadline reached
				harness.ReasonMaxTurns: perRun, // steps ran out first, task still has time
			}
			st.MaxTurns = resolveTaskTimeoutTurns(agentKey)
		}
	}
	return st
}
