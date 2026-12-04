package agent

import (
	"bytes"
	"text/template"
	"time"
)

// PromptOverride, if set, returns the stored system-prompt template for an agent
// key and whether one exists. The server wires it to the PG agent_prompts table.
// When nil or no override exists, agents use their built-in default prompt — so
// behavior is identical until a user edits a prompt in the UI.
var PromptOverride func(agentKey string) (string, bool)

// OpsecEnabled is wired by the server to the persisted global setting. Keeping
// the block here makes it a code-owned runtime tail: database-edited prompts
// cannot accidentally remove the operational safety guidance.
var OpsecEnabled func() bool

const opsecPromptBlock = `[OPSEC guidelines (hard constraints, second only to the authorized scope and the task's operating constraints)]

- Reuse existing traffic, browser sessions and verified evidence first; when something can be done via traffic_search/traffic_get or the browser, do not repeat direct requests.
- All interaction with the target must go through the platform-configured recording proxy or the browser tools, so every request is traceable.
- Do not access the target directly with the default request headers of bare curl, urllib, requests or similar tools. Prefer reusing request characteristics from the target's existing traffic such as User-Agent, Accept, Referer and Cookie; the default UA of the platform HTTP tools and capture templates is supplied by the system's randomization policy, redirects and retries of the same request must keep it consistent, and an explicitly configured UA takes precedence.
- Do not bypass certificate validation with -k, --ignore-https-errors, verify=False or similar; when the platform proxy CA is configured, validate normally.
- No bulk concurrency, rapid loops, unbounded retries, port sweeps, directory brute-forcing or large-scale scanning; on rate limiting, CAPTCHAs, a WAF or abnormal responses, stop the current direction immediately and do not continue it by switching the UA.
- OPSEC does not expand the authorized scope; do not access targets, hosts, ports, paths or accounts outside the authorized scope.
- Recording of requests and responses is handled by the platform proxy and browser; do not additionally copy full request headers, cookies or response bodies.`

// Prompt-variable structs — fields mirror each agent's catalog (docs §5a) so a
// user template referencing a catalog variable renders; referencing anything else
// fails template execution and falls back to the built-in default.
type PlannerVars struct{ Goal, Scope, AssetSummary, DataDir, Now string }
type WorkerVars struct{ ProxyAddr, WorkerName, DataDir, Now string }
type MainVars struct{ Goal, AssetSummary, FindingsSummary, DataDir, Now string }
type GoalsVars struct{ EngagementDescription, DataDir, Now string }

// nowStr is the server-local wall-clock string exposed as the universal {{.Now}}
// prompt variable. renderSystem runs on every agent turn/round, so this is fresh
// each run — a prompt can subtract it from a fixed start stamp to reason about
// elapsed time (e.g. a timed benchmark's "last N hours" window).
func nowStr() string { return time.Now().Format("2006-01-02 15:04:05 MST") }

// renderSystem returns the rendered system-prompt BODY (section [A]) for agentKey.
// Precedence: the DB-stored template (if any) over the built-in default template
// (def). BOTH are Go templates now — the built-in default is seeded into the DB
// verbatim, so the two paths render identically until a user edits the prompt.
// Rendering always runs (def used to be pre-substituted plain text; it is now a
// {{.Var}} template like the DB one). On any render error we fall back to the
// default template, then to the raw default string — an agent never starts with a
// half-rendered prompt. Callers append the code-owned tail (trafficTool / intermediate
// artifact output rule) AFTER this, so those can't be edited away via the DB body.
func renderSystem(agentKey, def string, vars any) string {
	tmpl := def
	if PromptOverride != nil {
		if t, ok := PromptOverride(agentKey); ok && t != "" {
			tmpl = t
		}
	}
	if out, err := renderTmpl(tmpl, vars); err == nil {
		if OpsecEnabled != nil && OpsecEnabled() {
			return out + "\n\n" + opsecPromptBlock
		}
		return out
	}
	// DB template broke (e.g. references an out-of-catalog var) → code default.
	if out, err := renderTmpl(def, vars); err == nil {
		if OpsecEnabled != nil && OpsecEnabled() {
			return out + "\n\n" + opsecPromptBlock
		}
		return out
	}
	if OpsecEnabled != nil && OpsecEnabled() {
		return def + "\n\n" + opsecPromptBlock
	}
	return def
}

func renderTmpl(tmpl string, vars any) (string, error) {
	t, err := template.New("p").Option("missingkey=error").Parse(tmpl)
	if err != nil {
		return "", err
	}
	var b bytes.Buffer
	if err := t.Execute(&b, vars); err != nil {
		return "", err
	}
	return b.String(), nil
}
