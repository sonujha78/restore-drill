package chain

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sonujha78/restore-drill/internal/config"
)

func dur(d time.Duration) config.Duration { return config.Duration{Duration: d} }

func at(h, m, s int) time.Time { return time.Date(2026, 11, 27, h, m, s, 0, time.UTC) }

func tgt(freq, rpo time.Duration, min, max int) *config.Target {
	return &config.Target{
		Name: "t", Type: "sqlite",
		Frequency: dur(freq), RPO: dur(rpo),
		Retention: config.Retention{MinCopies: min, MaxCopies: max},
		Location:  config.Location{Pattern: "notes-*.db"},
	}
}

func bk(t time.Time) Backup {
	return Backup{File: "notes-" + t.Format("20060102T150405Z") + ".db", At: t, Known: true}
}

func kinds(r Report) string {
	var k []string
	for _, f := range r.Findings {
		k = append(k, f.Kind)
	}
	return strings.Join(k, ",")
}

// ---------- ParseTime ----------

func TestParseTime(t *testing.T) {
	cases := []struct {
		name, pattern string
		want          time.Time
		ok            bool
	}{
		{"orders-20261127T054337Z.dump", "orders-*.dump", time.Date(2026, 11, 27, 5, 43, 37, 0, time.UTC), true},
		{"files-20261127T054337Z.tar.gz", "files-*.tar.gz", time.Date(2026, 11, 27, 5, 43, 37, 0, time.UTC), true},
		{"notes-20261127T054337Z.db", "notes-*.db", time.Date(2026, 11, 27, 5, 43, 37, 0, time.UTC), true},
		{"notes-latest.db", "notes-*.db", time.Time{}, false},
		{"notes-20261327T054337Z.db", "notes-*.db", time.Time{}, false},
		{"notes-20261127T256337Z.db", "notes-*.db", time.Time{}, false},
		{"notes-2026-11-27.db", "notes-*.db", time.Time{}, false},
		{"other-20261127T054337Z.db", "notes-*.db", time.Time{}, false},
		{"notes-20261127T054337Z.db", "no-star.db", time.Time{}, false},
	}
	for _, c := range cases {
		got, ok := ParseTime(c.name, c.pattern)
		if ok != c.ok || (ok && !got.Equal(c.want)) {
			t.Errorf("ParseTime(%q, %q) = %v, %v, want %v, %v", c.name, c.pattern, got, ok, c.want, c.ok)
		}
	}
}

// ---------- gaps ----------

func TestHealthyHourlyChainHasNoFindings(t *testing.T) {
	bs := []Backup{bk(at(1, 0, 0)), bk(at(2, 0, 0)), bk(at(3, 0, 0)), bk(at(4, 0, 0))}
	r := Analyze(tgt(time.Hour, 2*time.Hour, 3, 7), bs, at(4, 30, 0))
	if len(r.Findings) != 0 || r.Count != 4 {
		t.Fatalf("findings = %q (count %d), want none for a healthy chain", kinds(r), r.Count)
	}
	if !r.AgeKnown || r.Age != 30*time.Minute {
		t.Fatalf("Age = %v known %v, want 30m", r.Age, r.AgeKnown)
	}
}

// tolerance = frequency / 2 = 30m, so a gap of exactly 1h30m is allowed.
func TestGapBoundary(t *testing.T) {
	ok := []Backup{bk(at(1, 0, 0)), bk(at(2, 30, 0)), bk(at(3, 30, 0))}
	if r := Analyze(tgt(time.Hour, 5*time.Hour, 3, 7), ok, at(3, 40, 0)); strings.Contains(kinds(r), "gap") {
		t.Fatalf("a gap of exactly frequency+tolerance was reported: %q", kinds(r))
	}
	bad := []Backup{bk(at(1, 0, 0)), bk(at(2, 30, 1)), bk(at(3, 30, 0))}
	r := Analyze(tgt(time.Hour, 5*time.Hour, 3, 7), bad, at(3, 40, 0))
	if kinds(r) != "gap" {
		t.Fatalf("findings = %q, want exactly one gap one second past the tolerance", kinds(r))
	}
	if !strings.Contains(r.Findings[0].Detail, "1h30m1s") {
		t.Fatalf("detail = %q, want the gap length 1h30m1s", r.Findings[0].Detail)
	}
}

func TestMissedBackupsShowAsOneGapPerHole(t *testing.T) {
	bs := []Backup{bk(at(1, 0, 0)), bk(at(2, 0, 0)), bk(at(7, 0, 0)), bk(at(8, 0, 0))}
	r := Analyze(tgt(time.Hour, 5*time.Hour, 3, 7), bs, at(8, 10, 0))
	if kinds(r) != "gap" || !strings.Contains(r.Findings[0].Detail, "5h0m0s") {
		t.Fatalf("findings = %q %v, want one gap of 5h0m0s", kinds(r), r.Findings)
	}
}

func TestUnsortedInputGivesTheSameResult(t *testing.T) {
	a := []Backup{bk(at(1, 0, 0)), bk(at(2, 0, 0)), bk(at(7, 0, 0))}
	b := []Backup{bk(at(7, 0, 0)), bk(at(1, 0, 0)), bk(at(2, 0, 0))}
	tg := tgt(time.Hour, 5*time.Hour, 3, 7)
	ra, rb := Analyze(tg, a, at(7, 10, 0)), Analyze(tg, b, at(7, 10, 0))
	if kinds(ra) != kinds(rb) || ra.Count != rb.Count || ra.Newest.File != rb.Newest.File {
		t.Fatalf("order changed the result: %q vs %q", kinds(ra), kinds(rb))
	}
}

func TestOneBackupHasNoGap(t *testing.T) {
	r := Analyze(tgt(time.Hour, 2*time.Hour, 3, 7), []Backup{bk(at(4, 0, 0))}, at(4, 10, 0))
	if kinds(r) != "too_few" {
		t.Fatalf("findings = %q, want only too_few", kinds(r))
	}
}

// ---------- newest backup versus RPO ----------

func TestNewestOlderThanRPO(t *testing.T) {
	bs := []Backup{bk(at(1, 0, 0)), bk(at(2, 0, 0)), bk(at(3, 0, 0))}
	if r := Analyze(tgt(time.Hour, 2*time.Hour, 3, 7), bs, at(5, 0, 0)); strings.Contains(kinds(r), "stale") {
		t.Fatalf("exactly at the RPO was reported stale: %q", kinds(r))
	}
	r := Analyze(tgt(time.Hour, 2*time.Hour, 3, 7), bs, at(5, 0, 1))
	if !strings.Contains(kinds(r), "stale") {
		t.Fatalf("findings = %q, want stale one second past the RPO", kinds(r))
	}
	if r.Age != 2*time.Hour+time.Second {
		t.Fatalf("Age = %v, want 2h0m1s", r.Age)
	}
}

func TestNewestInTheFutureIsNotTrusted(t *testing.T) {
	r := Analyze(tgt(time.Hour, 2*time.Hour, 1, 7), []Backup{bk(at(9, 0, 0))}, at(8, 0, 0))
	if !strings.Contains(kinds(r), "clock_skew") || r.AgeKnown {
		t.Fatalf("findings = %q, age known %v, want clock_skew and an unknown age", kinds(r), r.AgeKnown)
	}
}

// ---------- retention ----------

func TestRetention(t *testing.T) {
	mk := func(n int) []Backup {
		var bs []Backup
		for i := 0; i < n; i++ {
			bs = append(bs, bk(at(1+i, 0, 0)))
		}
		return bs
	}
	cases := []struct {
		n    int
		want string
	}{{2, "too_few"}, {3, ""}, {5, ""}, {7, ""}, {8, "too_many"}}
	for _, c := range cases {
		r := Analyze(tgt(time.Hour, 20*time.Hour, 3, 7), mk(c.n), at(1+c.n, 10, 0))
		if got := kinds(r); got != c.want {
			t.Errorf("%d copies: findings = %q, want %q", c.n, got, c.want)
		}
	}
}

// ---------- unknown times and no backups ----------

func TestBackupWithoutAReadableTimeIsAFindingNotAGuess(t *testing.T) {
	bs := []Backup{bk(at(1, 0, 0)), {File: "notes-latest.db"}, bk(at(2, 0, 0))}
	r := Analyze(tgt(time.Hour, 5*time.Hour, 3, 7), bs, at(2, 10, 0))
	if r.Count != 3 || !strings.Contains(kinds(r), "no_timestamp") {
		t.Fatalf("count %d, findings %q, want 3 backups and a no_timestamp finding", r.Count, kinds(r))
	}
	if strings.Contains(kinds(r), "gap") {
		t.Fatalf("a gap was computed using a file without a time: %q", kinds(r))
	}
}

func TestOnlyUnreadableTimesMeansNoAge(t *testing.T) {
	r := Analyze(tgt(time.Hour, 2*time.Hour, 1, 7), []Backup{{File: "notes-latest.db"}}, at(2, 0, 0))
	if r.AgeKnown || r.Newest != nil {
		t.Fatalf("age known %v, newest %v, want neither", r.AgeKnown, r.Newest)
	}
}

func TestNoBackupsAtAll(t *testing.T) {
	r := Analyze(tgt(time.Hour, 2*time.Hour, 3, 7), nil, at(2, 0, 0))
	if r.Count != 0 || !strings.Contains(kinds(r), "no_backups") {
		t.Fatalf("count %d, findings %q, want no_backups", r.Count, kinds(r))
	}
}

func TestAnalyzeIsDeterministic(t *testing.T) {
	bs := []Backup{bk(at(1, 0, 0)), bk(at(5, 0, 0)), bk(at(6, 0, 0))}
	tg := tgt(time.Hour, 5*time.Hour, 5, 7)
	a, b := Analyze(tg, bs, at(7, 0, 0)), Analyze(tg, bs, at(7, 0, 0))
	if kinds(a) != kinds(b) || len(a.Findings) != len(b.Findings) {
		t.Fatalf("two runs differ: %q vs %q", kinds(a), kinds(b))
	}
	for i := range a.Findings {
		if a.Findings[i] != b.Findings[i] {
			t.Fatalf("finding %d differs: %+v vs %+v", i, a.Findings[i], b.Findings[i])
		}
	}
}

// ---------- Scan reads the real directory ----------

func TestScanListsMatchingFilesOnly(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"notes-20261127T010000Z.db", "notes-20261127T020000Z.db", "notes-latest.db", "SHA256SUMS", "other.txt"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "notes-20261127T030000Z.db"), 0o700); err != nil {
		t.Fatal(err)
	}
	tg := tgt(time.Hour, 2*time.Hour, 1, 7)
	tg.Location.Dir = dir
	bs, err := Scan(tg)
	if err != nil || len(bs) != 3 {
		t.Fatalf("Scan = %d backups, %v, want 3 (two timestamped files and notes-latest.db, no directory)", len(bs), err)
	}
	known := 0
	for _, b := range bs {
		if b.Known {
			known++
		}
	}
	if known != 2 {
		t.Fatalf("%d backups with a readable time, want 2", known)
	}
	tg.Location.Dir = filepath.Join(dir, "missing")
	if bs, err := Scan(tg); err != nil || len(bs) != 0 {
		t.Fatalf("missing dir: Scan = %d, %v, want 0 and no error", len(bs), err)
	}
}
