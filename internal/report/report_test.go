package report

import (
	"bytes"
	"strings"
	"testing"

	"github.com/sonujha78/restore-drill/internal/drill"
)

func i64(n int64) *int64 { return &n }

func sample() *drill.Result {
	return &drill.Result{
		Version: 1, StartedAt: "2026-11-27T10:00:00Z", FinishedAt: "2026-11-27T10:06:40Z",
		Targets: []drill.TargetResult{{
			Name: "a", Type: "sqlite", Status: "verified", File: "n-1.db",
			Checks: []drill.CheckResult{{Name: "checksum", Status: "pass", Detail: "sha256 matches"}},
			RTONs:  i64(400e9), RTOTargetNs: 600e9, RTOStatus: "within",
			RPONs: i64(2850e9), RPOTargetNs: 7200e9, RPOStatus: "within",
			Chain: drill.ChainResult{Count: 3, Newest: "n-1.db"},
		}},
		Gate: drill.Gate{Exit: 0, Decision: "ok", Reasons: []string{}},
	}
}

func TestRenderShowsStatusEvidenceNumbersAndGate(t *testing.T) {
	out := string(Render(sample(), nil))
	for _, want := range []string{"| a | sqlite | verified |", "checksum", "sha256 matches", "6m40s", "47m30s", "Gate: ok"} {
		if !strings.Contains(out, want) {
			t.Errorf("report lacks %q:\n%s", want, out)
		}
	}
}

func TestRenderIsDeterministic(t *testing.T) {
	if !bytes.Equal(Render(sample(), nil), Render(sample(), nil)) {
		t.Fatal("same result gave different reports")
	}
}

func TestRenderUnverifiedIsExplained(t *testing.T) {
	r := sample()
	r.Targets[0].Status = "unverified"
	r.Targets[0].RPONs, r.Targets[0].RPOStatus = nil, "unknown"
	r.Targets[0].RPOReason = "no canary configured, RPO cannot be measured"
	out := string(Render(r, nil))
	if !strings.Contains(out, "RPO cannot be measured") || !strings.Contains(out, "unverified") {
		t.Fatalf("unverified not explained:\n%s", out)
	}
}

func TestRenderShowsOverrideReason(t *testing.T) {
	r := sample()
	r.Gate = drill.Gate{Exit: 0, Decision: "ok_overridden", Reasons: []string{"a: chain gap"}, Override: drill.Override{Reason: "maintenance", Applied: true}}
	out := string(Render(r, nil))
	if !strings.Contains(out, "maintenance") || !strings.Contains(out, "ok_overridden") {
		t.Fatalf("override missing:\n%s", out)
	}
}

func TestTrendAgainstPreviousDrill(t *testing.T) {
	prev := sample()
	prev.Targets[0].Status = "failed"
	cur := sample()
	out := string(Render(cur, prev))
	if !strings.Contains(out, "failed -> verified") {
		t.Fatalf("trend missing:\n%s", out)
	}
	if !strings.Contains(string(Render(cur, nil)), "no previous drill") {
		t.Fatal("first drill should say there is no previous drill")
	}
}
