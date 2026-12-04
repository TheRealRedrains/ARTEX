package agent

import (
	"log"
	"path/filepath"

	"github.com/Autumn-27/norma/agentcore"
	"github.com/Autumn-27/norma/noaadapter"
)

// noaWarn returns a diagnostics sink tagging non-fatal noa messages with the
// session, routed through the package logger (agents have no per-instance one).
func noaWarn(session string) func(string) {
	return func(msg string) { log.Printf("[noa] %s: %s", session, msg) }
}

// noa is the "model-driven context compaction" mechanism introduced in norma v0.4.0,
// toggled by the user in system settings as an experimental platform feature. It is
// mutually exclusive with built-in compaction: noaadapter.Enable is the only entry point
// and attaches the context takeover (Compactor), the Compress tool and three resident
// prompt sections at once; not calling Enable means it is off (built-in compaction works
// as usual). The toggle is resolved by the noaEnabledFn injected into each agent, read
// once per run, so a change only affects runs started afterwards, with no agent rebuild.

// enableNoa wires noa into opts when the resolver reports it enabled. archiveRoot is the
// persistent base directory for compressed originals (the global workDir; all agents use
// <workDir>/noa rather than scattering across task/intent directories), and sessionID
// names the archive subdirectory under it (globally unique, so no collisions).
//
// noa is experimental: a failure to wire it in must not interrupt a real task. On error
// it reports via onWarn and falls back to built-in compaction.
// On success it clears opts.Compaction so agentcore does not warn about "two context
// managers set at once".
func enableNoa(opts *agentcore.Options, enabled func() bool, archiveRoot, sessionID string, onWarn func(string)) {
	if enabled == nil || !enabled() {
		return
	}
	if opts.OnWarn == nil {
		opts.OnWarn = onWarn
	}
	if err := noaadapter.Enable(opts, noaadapter.Options{
		ArchiveBaseDir: filepath.Join(archiveRoot, "noa"),
		SessionID:      sessionID,
		OnWarn:         onWarn,
	}); err != nil {
		if onWarn != nil {
			onWarn("failed to enable noa compaction, falling back to built-in compaction: " + err.Error())
		}
		return
	}
	// Compactor overrides Compaction, but agentcore warns every time both are set; clear it explicitly.
	opts.Compaction = nil
}
