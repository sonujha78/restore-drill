#!/usr/bin/env bash
# Replays every recorded scenario: report must be byte-identical to the recorded one,
# and the recorded status and gate must match the ground truth written before the drill.
set -euo pipefail
cd "$(dirname "$0")/.."
bin=./bin/restore-drill; fails=0
for d in testdata/scenarios/*/; do
  s="$(basename "$d")"
  want_status="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["status"])' "$d/expected.json")"
  want_exit="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["gate_exit"])' "$d/expected.json")"
  got="$(python3 -c 'import json,sys; d=json.load(open(sys.argv[1])); print(d["gate"]["exit"], ",".join(sorted({t["status"] for t in d["targets"]})))' "$d/result.json")"
  if [ "$got" != "$want_exit $want_status" ]; then echo "FAIL $s: recorded '$got', expected '$want_exit $want_status'"; fails=$((fails+1)); continue; fi
  if ! diff -q <("$bin" report --result "$d/result.json") "$d/report.md" >/dev/null; then echo "FAIL $s: replayed report differs"; fails=$((fails+1)); continue; fi
  echo "ok   $s (status $want_status, gate $want_exit, report identical)"
done
[ "$fails" -eq 0 ] && echo "REPLAY: PASS" || { echo "REPLAY: FAIL ($fails)"; exit 1; }
