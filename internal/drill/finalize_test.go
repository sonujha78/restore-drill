package drill

import (
	"strings"
	"testing"
	"time"

	"github.com/sonujha78/restore-drill/internal/chain"
	"github.com/sonujha78/restore-drill/internal/exitcode"
)

func okTarget(name string) TargetResult {
	return TargetResult{Name: name, Status: StatusVerified, RTOStatus: "within", RPOStatus: "within"}
}

func resultOf(ts ...TargetResult) *Result {
	r := &Result{Version: ResultVersion, Targets: ts}
	r.Gate = Decide(r.Targets)
	return r
}

func rep(kinds ...string) chain.Report {
	r := chain.Report{Count: 3, Findings: []chain.Finding{}}
	for _, k := range kinds {
		r.Findings = append(r.Findings, chain.Finding{Kind: k, Detail: k + " detail"})
	}
	return r
}

func fin(t *testing.T, res *Result, reps map[string]chain.Report, opt Options) {
	t.Helper()
	if err := Finalize(res, reps, opt); err != nil {
		t.Fatalf("Finalize error: %v", err)
	}
}

func TestFinalizeCleanChainKeepsGateOK(t *testing.T) {
	res := resultOf(okTarget("a"))
	fin(t, res, map[string]chain.Report{"a": rep()}, Options{})
	if res.Gate.Exit != exitcode.OK || res.Targets[0].Chain.Count != 3 {
		t.Fatalf("gate %+v chain %+v, want ok and the chain recorded", res.Gate, res.Targets[0].Chain)
	}
}

func TestFinalizeChainFindingsDegradeButNeverChangeTheTargetStatus(t *testing.T) {
	for _, k := range []string{"gap", "stale", "too_few", "too_many", "clock_skew", "no_timestamp"} {
		res := resultOf(okTarget("a"))
		fin(t, res, map[string]chain.Report{"a": rep(k)}, Options{})
		if res.Gate.Exit != exitcode.Degraded || res.Targets[0].Status != StatusVerified {
			t.Errorf("%s: gate %d, status %q, want 1 and verified", k, res.Gate.Exit, res.Targets[0].Status)
		}
		if !strings.Contains(strings.Join(res.Gate.Reasons, " "), k) {
			t.Errorf("%s: reasons %v do not name the finding", k, res.Gate.Reasons)
		}
	}
}

func TestFinalizeNoBackupsFailsTheTarget(t *testing.T) {
	res := resultOf(okTarget("a"))
	fin(t, res, map[string]chain.Report{"a": rep("no_backups")}, Options{})
	if res.Targets[0].Status != StatusFailed || res.Gate.Exit != exitcode.NotRestorable {
		t.Fatalf("status %q, gate %d, want failed and 2", res.Targets[0].Status, res.Gate.Exit)
	}
}

func TestFinalizeMissingChainReportIsDegradedNotOK(t *testing.T) {
	res := resultOf(okTarget("a"))
	fin(t, res, map[string]chain.Report{}, Options{})
	if res.Gate.Exit != exitcode.Degraded {
		t.Fatalf("gate %d, want 1: a target whose chain was not checked must not look fine", res.Gate.Exit)
	}
}

func TestOverrideAcceptsADegradedGateAndRecordsTheReason(t *testing.T) {
	res := resultOf(okTarget("a"))
	fin(t, res, map[string]chain.Report{"a": rep("too_few")}, Options{OverrideSet: true, OverrideReason: "  maintenance window, ticket 42 "})
	g := res.Gate
	if g.Exit != exitcode.OK || g.Decision != "ok_overridden" || !g.Override.Applied || g.Override.Reason != "maintenance window, ticket 42" {
		t.Fatalf("gate = %+v, want exit 0, ok_overridden, applied, trimmed reason", g)
	}
	if len(g.Reasons) == 0 {
		t.Fatal("the reasons were hidden by the override")
	}
}

func TestOverrideNeedsARealReason(t *testing.T) {
	for _, r := range []string{"", "   ", "\t\n"} {
		res := resultOf(okTarget("a"))
		if err := Finalize(res, map[string]chain.Report{"a": rep("too_few")}, Options{OverrideSet: true, OverrideReason: r}); err == nil {
			t.Errorf("reason %q was accepted", r)
		}
	}
}

func TestOverrideNeverTurnsAFailureIntoAPass(t *testing.T) {
	res := resultOf(TargetResult{Name: "a", Status: StatusFailed, RTOStatus: "unknown", RPOStatus: "unknown"})
	fin(t, res, map[string]chain.Report{"a": rep()}, Options{OverrideSet: true, OverrideReason: "please"})
	if res.Gate.Exit != exitcode.NotRestorable || res.Gate.Override.Applied || res.Gate.Override.Reason != "please" {
		t.Fatalf("gate = %+v, want exit 2, not applied, reason still recorded", res.Gate)
	}
}

func TestOverrideOnACleanGateIsNotApplied(t *testing.T) {
	res := resultOf(okTarget("a"))
	fin(t, res, map[string]chain.Report{"a": rep()}, Options{OverrideSet: true, OverrideReason: "just in case"})
	if res.Gate.Exit != exitcode.OK || res.Gate.Decision != "ok" || res.Gate.Override.Applied {
		t.Fatalf("gate = %+v, want a plain ok with nothing applied", res.Gate)
	}
}

func TestFinalizeAgeIsRecorded(t *testing.T) {
	res := resultOf(okTarget("a"))
	r := rep()
	n := chain.Backup{File: "x-1.db"}
	r.Newest, r.Age, r.AgeKnown = &n, 30*time.Minute, true
	fin(t, res, map[string]chain.Report{"a": r}, Options{})
	c := res.Targets[0].Chain
	if c.Newest != "x-1.db" || c.AgeNs == nil || time.Duration(*c.AgeNs) != 30*time.Minute {
		t.Fatalf("chain = %+v, want newest x-1.db and age 30m", c)
	}
}
