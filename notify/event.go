package notify

// Snapshot is the contract for the notification_events.snapshot JSONB column. It is
// written by the db layer's finding-persistence transaction and read by the server
// layer's delivery engine and filter matching. It lives in this package because it is
// a "notification domain" payload: db only serializes it and does not interpret the fields.
//
// Why the finding fields are stored redundantly instead of looked up at render time:
// findings get renamed, re-rated, and change status after the fact, while the pushed
// content should reflect the conclusion **at the time of the event** — a lookup would
// produce the dangerously misleading "later downgraded to low". As a bonus, fan-out and
// rendering do not have to JOIN the findings/tasks/assets tables.
type Snapshot struct {
	// Event type: finding_created / finding_status_changed
	Kind      string  `json:"kind"`
	FindingID int64   `json:"finding_id"`
	TaskID    int64   `json:"task_id"`
	VulnClass string  `json:"vulnclass"`
	Name      string  `json:"name"`
	Severity  string  `json:"severity"`
	Summary   string  `json:"summary"`
	AssetIDs  []int64 `json:"asset_ids"`
	// Non-empty only when kind=finding_status_changed.
	FromStatus string `json:"from_status,omitempty"`
	ToStatus   string `json:"to_status,omitempty"`
}

// Item is one finding to be pushed, for channel rendering.
type Item struct {
	FindingID int64
	Name      string
	VulnClass string
	Severity  string
	Summary   string
	// Assets are the resolved asset display names (e.g. domain/IP). Filled in by the
	// server layer — this package does not touch the database and cannot get names.
	Assets []string
	// DetailURL links back to the finding details; empty means public_base_url is not
	// configured, and rendering omits it.
	DetailURL string
	// Only for status-change events; when both are non-empty it renders as "Pending → Fixed".
	FromStatus string
	ToStatus   string
}

// IsStatusChange reports whether the item is a status-change event.
func (i Item) IsStatusChange() bool { return i.FromStatus != "" || i.ToStatus != "" }

// Title returns the item's display title: the human-assigned name first, falling back
// to the vulnclass, and a placeholder when both are empty — never an empty title.
func (i Item) Title() string {
	if i.Name != "" {
		return i.Name
	}
	if i.VulnClass != "" {
		return i.VulnClass
	}
	return "(unnamed finding)"
}

// Message is the full content of one channel send.
type Message struct {
	// Length 1 for a single push; a whole batch for a digest push.
	// An empty slice is invalid; callers must provide at least one item.
	Items []Item
	// Batch=true renders it as a digest message (different title, with time window and count).
	Batch bool
	// WindowMinutes is the digest period (minutes), used only when Batch=true for the
	// "in the last N minutes" text. Deliberately passed explicitly from config rather than
	// computed with time.Since at render time: rendering stays deterministic and testable.
	WindowMinutes int
	// HomeURL is the platform dashboard URL (global public_base_url); empty means no
	// dashboard link.
	HomeURL string
}
