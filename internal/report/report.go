// Package report renders a recorded drill result as Markdown. It reads only the
// result file, so replaying the same file always gives the same bytes.
package report

import (
	"fmt"
	"strings"
	"time"

	"github.com/sonujha78/restore-drill/internal/drill"
)

func dur(n *int64, round time.Duration) string {
	if n == nil {
		return "unknown"
	}
	return time.Duration(*n).Round(round).String()
}

// Render makes the Markdown report. prev may be nil (first drill).
func Render(cur, prev *drill.Result) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "# Restore drill report\n\nStarted %s, finished %s.\n\n", cur.StartedAt, cur.FinishedAt)
	fmt.Fprintf(&b, "## Status\n\n| Target | Type | Status | RTO | RPO | Backups in chain |\n|---|---|---|---|---|---|\n")
	for _, t := range cur.Targets {
		fmt.Fprintf(&b, "| %s | %s | %s | %s (target %s: %s) | %s (target %s: %s) | %d |\n",
			t.Name, t.Type, t.Status,
			dur(t.RTONs, time.Millisecond), time.Duration(t.RTOTargetNs), t.RTOStatus,
			dur(t.RPONs, time.Second), time.Duration(t.RPOTargetNs), t.RPOStatus, t.Chain.Count)
	}
	b.WriteString("\n## Evidence\n")
	for _, t := range cur.Targets {
		fmt.Fprintf(&b, "\n### %s (%s)\n\nFile: `%s`\n\n| Check | Result | Detail |\n|---|---|---|\n", t.Name, t.Status, t.File)
		for _, c := range t.Checks {
			fmt.Fprintf(&b, "| %s | %s | %s |\n", c.Name, c.Status, strings.ReplaceAll(c.Detail, "|", "/"))
		}
		if t.RPOReason != "" {
			fmt.Fprintf(&b, "\nRPO could not be measured: %s\n", t.RPOReason)
		}
		for _, f := range t.Chain.Findings {
			fmt.Fprintf(&b, "\nChain %s: %s\n", f.Kind, f.Detail)
		}
		for _, n := range t.Notes {
			fmt.Fprintf(&b, "\nNote: %s\n", n)
		}
	}
	b.WriteString("\n## Trend\n\n")
	if prev == nil {
		b.WriteString("There is no previous drill to compare with.\n")
	} else {
		old := map[string]drill.TargetResult{}
		for _, t := range prev.Targets {
			old[t.Name] = t
		}
		for _, t := range cur.Targets {
			if p, ok := old[t.Name]; ok {
				fmt.Fprintf(&b, "- %s: %s -> %s, RTO %s -> %s, RPO %s -> %s\n", t.Name, p.Status, t.Status,
					dur(p.RTONs, time.Millisecond), dur(t.RTONs, time.Millisecond), dur(p.RPONs, time.Second), dur(t.RPONs, time.Second))
			} else {
				fmt.Fprintf(&b, "- %s: new target, no earlier result\n", t.Name)
			}
		}
	}
	fmt.Fprintf(&b, "\n## Gate\n\nGate: %s (exit %d)\n", cur.Gate.Decision, cur.Gate.Exit)
	for _, r := range cur.Gate.Reasons {
		fmt.Fprintf(&b, "\n- %s", r)
	}
	if cur.Gate.Override.Reason != "" {
		fmt.Fprintf(&b, "\n\nOverride reason: %s (applied: %v)\n", cur.Gate.Override.Reason, cur.Gate.Override.Applied)
	}
	b.WriteString("\n")
	return []byte(b.String())
}
