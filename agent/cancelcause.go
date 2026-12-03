package agent

import (
	"context"
	"errors"
	"fmt"
)

// AbortCause names why an agent run's context was cancelled. Every cancellation
// site should attach one so the activity trace can report the real initiator.
type AbortCause struct {
	Code  string
	Short string
	Text  string
}

func (c *AbortCause) Error() string { return c.Text }

func cause(code, short, text string) *AbortCause {
	return &AbortCause{Code: code, Short: short, Text: text}
}

// Causef builds a cause that includes runtime-specific detail.
func Causef(code, short, format string, args ...any) *AbortCause {
	return &AbortCause{Code: code, Short: short, Text: fmt.Sprintf(format, args...)}
}

var (
	// Task-level execution context.
	AbortPausedBySchedule = cause("paused_by_schedule", "Schedule window ended; task paused", "The task will resume in the next scheduled window; this run has stopped")
	AbortPausedByProxy    = cause("paused_by_proxy", "Global proxy failure; task paused", "The global egress proxy connection failed and the task was paused; it will continue automatically once the proxy recovers")
	AbortPausedByUser     = cause("paused_by_user", "User paused the task",
		"The user paused the task through the task control API (POST /api/tasks/{id}/control, action=pause). This Planner/Worker run was cancelled deliberately; running intents return to the frontier(open) and are re-claimed and re-executed from the start after the task resumes")
	AbortPausedByOrchestrator = cause("paused_by_orchestrator", "Orchestration agent paused the task",
		"The orchestration agent called the pause_task tool to pause this task. This Planner/Worker run was cancelled deliberately; running intents return to the frontier(open) and are re-executed after it resumes")
	AbortTaskDeleted = cause("task_deleted", "Task deleted",
		"The task is being deleted (DELETE /api/tasks/{id}); the deletion barrier has cancelled the task's running Planner, Worker, and main agent, and this run's results will no longer be used")
	AbortPausedOnReload = cause("paused_on_reload", "Backend restored the task's paused state",
		"On startup the backend restored the task's paused state from the state persisted in the database. This run was cancelled; normally no agent is running during the restore phase")
	AbortGoalMet = cause("goal_met", "Planner judged the task goals met",
		"The planner judged the task goals met, set the task to done, and then cancelled the still-running Workers; those intents are marked stopped rather than failed")
	AbortNoResultStop = cause("no_result_stop", "No-result cutoff grace period exhausted",
		"The task reached the no-result checkpoint still short of the required finding count and severity; after a 90-second wrap-up grace period it was hard-cancelled. Intents are marked exhausted; facts and assets already written are retained")
	AbortSettleDrainTimeout = cause("settle_drain_timeout", "Task-timeout wrap-up wait exhausted",
		"After the task hit its timeout it waited for running Workers to wrap up gracefully, but the 90-second drain grace period was still not enough, so it was hard-cancelled. Intents are marked exhausted; facts and assets written during wrap-up are retained")

	// Per-work context.
	AbortKilledByPlanner = cause("killed_by_planner", "Planner terminated this intent",
		"The planner called kill_work to deliberately terminate this intent, usually meaning the direction went off track or is no longer worth pursuing; the intent is marked stopped and will not be re-claimed automatically")
	AbortWorkPausedByUser = cause("work_paused_by_user", "User paused this Worker intent",
		"The user paused the running Worker. This call was cancelled and the intent moved to paused; the already-registered intents, facts, findings, and activity records are all retained, and it re-executes from the start after resuming")
	AbortWorkCancelledByUser = cause("work_cancelled_by_user", "User deleted this Worker intent",
		"The user deleted the running Worker. This call was cancelled; after the Worker leaves the write section the server handles the intent per the deletion mode the user chose — a soft delete only marks it deleted and keeps all output, while a hard delete cascades to remove the intent and the downstream nodes supported only by it")
	AbortWorkFinished = cause("work_finished", "Worker finished normally and released its context",
		"The Worker finished normally and the engine released its context resources in detachWork. This is not an interruption; if it appears in an interruption message, a cancellation and the teardown event raced")
	AbortPausedRaceGuard = cause("paused_race_guard", "Refused to start a new run while the task is paused",
		"While the task is paused the engine refuses to issue a new execution context, to prevent a race between claim and pause from letting a Worker start anyway; already-claimed intents return to the frontier")

	// Main Agent and standalone conversation contexts.
	AbortChatStoppedByUser = cause("chat_stopped_by_user", "User stopped this conversation turn",
		"The user clicked stop, deliberately aborting this main-agent or conversation-agent run. The activity records already produced are retained, and the next message can still be sent")
	AbortChatPausedWithTask = cause("chat_paused_with_task", "Task pause also aborted the main-agent conversation",
		"When the user paused the task, the running main-agent conversation was cancelled along with it. The activity records already produced are retained; this turn's message is not replayed automatically after the task resumes")
	AbortChatTurnFinished = cause("chat_turn_finished", "This conversation turn finished normally and released its context",
		"This conversation turn finished normally and the server is releasing the turn's context resources. This is not an interruption; if it appears in an interruption message, a cancellation and the teardown event raced")

	// Process-level and per-run hard backstop.
	AbortShutdown = cause("shutdown", "Backend process is shutting down",
		"The backend process received SIGINT or SIGTERM and is restarting, updating, or shutting down. All running agents are cancelled; after a restart, leftover running intents are reset to open and re-executed")
	AbortRunHardTimeout = cause("run_hard_timeout", "Single-run hard-timeout backstop fired",
		"A single run exceeded its soft wall-clock budget plus extra grace, meaning a model request or some tool did not return for a long time, so normal turn-boundary wrap-up could not run. Focus on the last tool call that did not return before the interruption")
)

// AbortReason resolves the named cause attached to a cancelled run context.
func AbortReason(ctx context.Context) (code, short, text string, ok bool) {
	c := context.Cause(ctx)
	if c == nil {
		return "", "", "", false
	}
	var ac *AbortCause
	if errors.As(c, &ac) {
		return ac.Code, ac.Short, ac.Text, true
	}
	switch {
	case errors.Is(c, context.DeadlineExceeded):
		return "deadline_exceeded", "Upstream context reached its deadline",
			"The upstream context reached its deadline, but the setter did not attach a named cause via WithTimeoutCause: " + c.Error(), true
	case errors.Is(c, context.Canceled):
		return "canceled_no_cause", "Canceller attached no named cause",
			"The upstream context was cancelled, but the canceller did not attach a named cause via context.WithCancelCause; register a cause in agent/cancelcause.go and wire it into that cancellation point", true
	default:
		return "other", firstLine(c.Error(), 80), c.Error(), true
	}
}
