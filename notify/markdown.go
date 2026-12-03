package notify

import (
	"fmt"
	"strings"
)

// This file holds the message rendering shared by the "Markdown family" channels (DingTalk,
// WeCom). Feishu uses card JSON, Telegram uses HTML, and email uses HTML; each renders in its own
// adapter.

// maxAssetsShown is the maximum number of assets listed in a message. A finding can be anchored
// to dozens of assets; listing them all would blow up the message for no informational value —
// nobody reads the 4th domain onwards in an IM.
const maxAssetsShown = 3

// maxSummaryRunes is how many characters the summary is compressed to. An IM message is a
// "go look at the details" prompt, not the report itself; the full content is in the platform.
const maxSummaryRunes = 120

// markdownReservedBytes is reserved for the message header (summary line + severity breakdown +
// possible truncation notice) and footer (platform link). Whole-item packing subtracts it from the
// budget so the header and footer are never cut — once they are cut, the reader cannot even tell
// "which batch this is, and how many items are not shown".
const markdownReservedBytes = 320

// markdownEscape escapes markdown metacharacters.
//
// Why this is required: finding titles, summaries, classes, and asset display names all come from
// **untrusted sources** — titles and summaries are model output (and the model reads responses from
// the target under test), and asset urls are full scanned URLs (including target-controlled query
// strings). Without escaping, a finding titled
//
//	Login SQL injection\n[URGENT: click here to verify your account](http://attacker.tld)
//
// would render as a **clickable external link** in a security engineer's DingTalk/Feishu, and
// `![](http://attacker.tld/beacon)` would be fetched by the client on render, announcing "this
// finding has been viewed" and leaking the reader's IP. Even with benign content, injected bold or
// blockquotes can push severe findings below the fold.
//
// The escape set covers characters that change structure or create clickable elements: headings,
// links, emphasis, lists, quotes, strikethrough. `\` must be handled first, otherwise the
// backslashes added later would be escaped again.
func markdownEscape(s string) string {
	replacer := strings.NewReplacer(
		`\`, `\\`,
		"`", "\\`",
		"*", `\*`,
		"_", `\_`,
		"[", `\[`,
		"]", `\]`,
		"(", `\(`,
		")", `\)`,
		"!", `\!`,
		"#", `\#`,
		">", `\>`,
		"|", `\|`,
		"~", `\~`,
	)
	return replacer.Replace(s)
}

// markdownText collapses untrusted text to a single line and escapes it, for markdown bodies.
// Single-lining is the other half besides escaping: a newline by itself can forge a new list item
// or blockquote, and escaping characters cannot stop that.
func markdownText(s string, maxRunes int) string {
	return markdownEscape(OneLine(s, maxRunes))
}

// markdownTitle returns the message title (the IM platform's title bar/card title) as
// **unescaped raw text**.
//
// It is deliberately not escaped here: this title is shared by renderers in four contexts —
// markdown bodies, Telegram HTML, Feishu card plain_text, and the generic Webhook JSON and email
// subject. Each context has different escaping rules (markdown escaping inside HTML leaves visible
// backslashes; inside JSON it corrupts the data), so escaping must be done by each output, see
// writeItem / feishuItemLines / telegramEscape. Markdown escaping was once added in this shared
// function, and Telegram messages ended up showing visible backslashes like `\(1\)`.
func markdownTitle(m Message) string {
	if m.Batch {
		return fmt.Sprintf("Findings digest · %s", findingCount(len(m.Items)))
	}
	if len(m.Items) == 0 {
		return "Finding notification"
	}
	it := m.Items[0]
	return fmt.Sprintf("[%s] %s", SeverityLabel(it.Severity), OneLine(it.Title(), 0))
}

// markdownBody renders the message body, returning the body and **the number of items actually
// written**.
//
// The returned kept is the number of items this delivery really delivers; the caller marks only
// the first kept items as delivered — items kept out by the channel's length limit must wait for
// the next batch rather than being marked successful along with the rest. This is exactly where
// "silent loss" came from: the message was truncated but the delivery records showed everything
// delivered, with nowhere to see that the tail was never sent.
//
// maxBytes<=0 means no limit.
func markdownBody(m Message, maxBytes int) (string, int) {
	if !m.Batch {
		if len(m.Items) == 0 {
			return "", 0
		}
		var b strings.Builder
		writeItem(&b, m.Items[0], "", true)
		// A single message is sent even if over-long (the final truncation is the safety net):
		// partial information about a finding beats sending nothing.
		return TruncateBytes(b.String(), maxBytes), 1
	}

	footer := ""
	if m.HomeURL != "" {
		footer = fmt.Sprintf("\n[View all on the platform](%s)\n", m.HomeURL)
	}
	kept := packItemCount(m.Items, maxBytes, markdownReservedBytes, footer, byteSize, func(it Item, idx int) string {
		var b strings.Builder
		writeItem(&b, it, fmt.Sprintf("%d. ", idx+1), false)
		return b.String()
	})

	items := m.Items[:kept]
	var b strings.Builder
	b.WriteString(markdownBatchIntro(m, items, len(m.Items)))
	for i, it := range items {
		writeItem(&b, it, fmt.Sprintf("%d. ", i+1), false)
	}
	b.WriteString(footer)
	return TruncateBytes(b.String(), maxBytes), kept
}

// markdownBatchIntro renders the opening of a digest message: time window, count, and severity
// breakdown. With these, the recipient can decide whether the batch needs immediate attention
// without opening the platform.
//
// items are the items **actually included**, total is how many the batch should have. When they
// differ, it must say "how many more are in the next message" — otherwise the reader would assume
// the number in the header is everything, and the items never sent would not exist anywhere in the
// UI.
func markdownBatchIntro(m Message, items []Item, total int) string {
	var b strings.Builder
	if m.WindowMinutes > 0 {
		fmt.Fprintf(&b, "**%s in the last %d minutes**", newFindingCount(total), m.WindowMinutes)
	} else {
		fmt.Fprintf(&b, "**%s**", newFindingCount(total))
	}
	if extra := total - len(items); extra > 0 {
		fmt.Fprintf(&b, " (this message shows the first %d; the remaining %d will follow in the next message)", len(items), extra)
	}
	// Give a per-severity breakdown so the reader sees at a glance whether anything is critical.
	// Count only the items **actually included in this message**, so "Critical 3" matches the
	// items that can be counted below.
	counts := map[string]int{}
	for _, it := range items {
		counts[it.Severity]++
	}
	var parts []string
	for _, sev := range []string{"critical", "high", "medium", "low"} {
		if n := counts[sev]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", SeverityLabel(sev), n))
		}
	}
	if len(parts) > 0 {
		b.WriteString("\n" + strings.Join(parts, " · "))
	}
	b.WriteString("\n\n")
	return b.String()
}

// writeItem renders a single finding item.
//
// prefix is the number in a digest list; single=true renders the full version (with summary and
// link back), while a digest list renders a single summary line — otherwise a 50-item digest
// would become a long document.
//
// All external content (title/class/assets/summary) goes through markdownText: single-lined +
// escaped. The link back is built from the admin-configured public_base_url, is not untrusted
// content, and must be a clickable link, so it is output as-is.
func writeItem(b *strings.Builder, it Item, prefix string, single bool) {
	line := fmt.Sprintf("%s**%s · %s**", prefix, SeverityLabel(it.Severity), markdownText(it.Title(), 0))
	if !single {
		// Digest mode: one line, with compressed assets and summary appended.
		var extras []string
		if a := assetLine(it.Assets, maxAssetsShown); a != "" {
			extras = append(extras, markdownText(a, 0))
		}
		if it.Summary != "" {
			extras = append(extras, markdownText(it.Summary, 60))
		}
		if len(extras) > 0 {
			line += " — " + strings.Join(extras, " · ")
		}
		b.WriteString(line + "\n")
		return
	}
	b.WriteString(line + "\n")
	if it.IsStatusChange() {
		fmt.Fprintf(b, "**Status change**: %s → %s\n",
			markdownText(StatusLabel(it.FromStatus), 0), markdownText(StatusLabel(it.ToStatus), 0))
	}
	if it.VulnClass != "" && it.VulnClass != it.Title() {
		fmt.Fprintf(b, "**Type**: %s\n", markdownText(it.VulnClass, 0))
	}
	if a := assetLine(it.Assets, maxAssetsShown); a != "" {
		fmt.Fprintf(b, "**Assets**: %s\n", markdownText(a, 0))
	}
	if it.Summary != "" {
		if s := markdownText(it.Summary, maxSummaryRunes); s != "" {
			fmt.Fprintf(b, "**Summary**: %s\n", s)
		}
	}
	if it.DetailURL != "" {
		fmt.Fprintf(b, "[View details](%s)\n", it.DetailURL)
	}
}

// findingCount renders "1 finding" / "N findings".
func findingCount(n int) string {
	if n == 1 {
		return "1 finding"
	}
	return itoa(n) + " findings"
}

// newFindingCount renders "1 new finding" / "N new findings".
func newFindingCount(n int) string {
	if n == 1 {
		return "1 new finding"
	}
	return itoa(n) + " new findings"
}
