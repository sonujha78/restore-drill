package drill

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/sonujha78/restore-drill/internal/chain"
	"github.com/sonujha78/restore-drill/internal/exitcode"
)

// Finalize adds the chain findings and the override to a drill result, and
// recomputes the gate. Chain findings never change a target's status, except
// that a chain with no backups at all makes the target failed. A target whose
// chain was not checked counts as degraded, never as fine. An override accepts
// a degraded gate only, and its reason is always recorded.
func Finalize(res *Result, chains map[string]chain.Report, opt Options) error {
	reason := strings.TrimSpace(opt.OverrideReason)
	if opt.OverrideSet && reason == "" {
		return errors.New("an override needs a non-empty reason")
	}

	var extra []string
	for i := range res.Targets {
		t := &res.Targets[i]
		r, ok := chains[t.Name]
		if !ok {
			extra = append(extra, t.Name+": backup chain was not checked")
			continue
		}
		t.Chain = ChainResult{Count: r.Count, Findings: []ChainFinding{}}
		if r.Newest != nil {
			t.Chain.Newest = r.Newest.File
		}
		if r.AgeKnown {
			n := int64(r.Age)
			t.Chain.AgeNs = &n
		}
		for _, f := range r.Findings {
			t.Chain.Findings = append(t.Chain.Findings, ChainFinding{Kind: f.Kind, Detail: f.Detail})
			if f.Kind == "no_backups" {
				t.Status = StatusFailed
			}
			extra = append(extra, fmt.Sprintf("%s: chain %s: %s", t.Name, f.Kind, f.Detail))
		}
	}

	g := Decide(res.Targets)
	if len(extra) > 0 && g.Exit < exitcode.Degraded {
		g.Exit, g.Decision = exitcode.Degraded, "degraded"
	}
	g.Reasons = append(g.Reasons, extra...)
	g.Override = Override{Reason: reason}
	if opt.OverrideSet && g.Exit == exitcode.Degraded {
		g.Exit, g.Decision, g.Override.Applied = exitcode.OK, "ok_overridden", true
	}
	res.Gate = g
	return nil
}

var _ = time.Second
