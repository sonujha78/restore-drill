// Package chain looks at ALL backups of a target, not just the newest: gaps in
// the schedule, a newest backup older than the RPO, and the retention rule.
// It works from file names only and never opens a backup. The time of a backup
// is the UTC timestamp in its name, never the file's modification time.
package chain

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/sonujha78/restore-drill/internal/config"
)

const stampLayout = "20060102T150405Z"

// Backup is one file of a chain. Known is false when no time could be read from its name.
type Backup struct {
	File  string
	At    time.Time
	Known bool
}

// Finding is one thing wrong with the chain.
type Finding struct {
	Kind   string
	Detail string
}

// Report is the outcome of the chain checks of one target.
type Report struct {
	Count    int
	Newest   *Backup
	Age      time.Duration
	AgeKnown bool
	Findings []Finding
}

// ParseTime reads the UTC timestamp that sits where the * is in the pattern.
// A name that does not fit, or holds an impossible date, gives false.
func ParseTime(name, pattern string) (time.Time, bool) {
	i := strings.IndexByte(pattern, '*')
	if i < 0 {
		return time.Time{}, false
	}
	prefix, suffix := pattern[:i], pattern[i+1:]
	if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, suffix) || len(name) < len(prefix)+len(suffix) {
		return time.Time{}, false
	}
	stamp := name[len(prefix) : len(name)-len(suffix)]
	t, err := time.Parse(stampLayout, stamp)
	if err != nil {
		return time.Time{}, false
	}
	return t.UTC(), true
}

// Scan lists the regular files of the target's directory that match its pattern.
// A missing directory is an empty chain, not an error.
func Scan(t *config.Target) ([]Backup, error) {
	matches, err := filepath.Glob(filepath.Join(t.Location.Dir, t.Location.Pattern))
	if err != nil {
		return nil, err
	}
	var out []Backup
	for _, m := range matches {
		st, err := os.Lstat(m)
		if err != nil || !st.Mode().IsRegular() {
			continue
		}
		name := filepath.Base(m)
		at, ok := ParseTime(name, t.Location.Pattern)
		out = append(out, Backup{File: name, At: at, Known: ok})
	}
	return out, nil
}

// Analyze applies the chain checks. The gap tolerance is frequency/2, a design
// value that has not been tuned on real schedules. Only backups with a readable
// time take part in the gap and age checks.
func Analyze(t *config.Target, bs []Backup, now time.Time) Report {
	r := Report{Count: len(bs), Findings: []Finding{}}
	add := func(kind, format string, a ...any) {
		r.Findings = append(r.Findings, Finding{Kind: kind, Detail: fmt.Sprintf(format, a...)})
	}
	if len(bs) == 0 {
		add("no_backups", "no backup file matches %s", t.Location.Pattern)
		return r
	}

	var known []Backup
	unknown := 0
	for _, b := range bs {
		if b.Known {
			known = append(known, b)
		} else {
			unknown++
		}
	}
	sort.Slice(known, func(i, j int) bool {
		if !known[i].At.Equal(known[j].At) {
			return known[i].At.Before(known[j].At)
		}
		return known[i].File < known[j].File
	})
	if unknown > 0 {
		add("no_timestamp", "%d backup file(s) have no readable UTC timestamp in their name, so they are not used for gap or age checks", unknown)
	}

	limit := t.Frequency.Duration + t.Frequency.Duration/2
	for i := 1; i < len(known); i++ {
		if gap := known[i].At.Sub(known[i-1].At); gap > limit {
			add("gap", "%s of silence between %s and %s (expected every %s, tolerance %s)",
				gap, known[i-1].File, known[i].File, t.Frequency.Duration, t.Frequency.Duration/2)
		}
	}

	if len(known) > 0 {
		n := known[len(known)-1]
		r.Newest = &n
		if n.At.After(now) {
			add("clock_skew", "newest backup %s is dated %s in the future of the drill clock, its age cannot be trusted", n.File, n.At.Sub(now))
		} else {
			r.Age, r.AgeKnown = now.Sub(n.At), true
			if r.Age > t.RPO.Duration {
				add("stale", "newest backup %s is %s old, older than the RPO target %s", n.File, r.Age, t.RPO.Duration)
			}
		}
	}

	if len(bs) < t.Retention.MinCopies {
		add("too_few", "%d backup(s) exist, retention needs at least %d", len(bs), t.Retention.MinCopies)
	}
	if len(bs) > t.Retention.MaxCopies {
		add("too_many", "%d backups exist, retention allows at most %d", len(bs), t.Retention.MaxCopies)
	}
	return r
}
