#!/usr/bin/env bash
# Fault injector. usage: scripts/inject.sh SCENARIO OUTDIR
# 1) writes OUTDIR/expected.json (ground truth) BEFORE any fault is applied,
# 2) copies the newest real backups into OUTDIR/backups, 3) applies the fault to the COPY,
# 4) writes OUTDIR/targets.yaml pointing at the copy. Real backups are never touched.
set -euo pipefail
cd "$(dirname "$0")/.."
S="$1"; O="$2"; mkdir -p "$O/backups"
case "$S" in
  healthy)     T="pg-orders sqlite-notes files-tar"; EXP='{"scenario":"healthy","status":"verified","gate_exit":0}' ;;
  bitflip)     T="sqlite-notes"; EXP='{"scenario":"bitflip","status":"failed","gate_exit":2}' ;;
  truncated)   T="sqlite-notes"; EXP='{"scenario":"truncated","status":"failed","gate_exit":2}' ;;
  emptyvalid)  T="sqlite-notes"; EXP='{"scenario":"emptyvalid","status":"failed","gate_exit":2}' ;;
  stale)       T="sqlite-notes"; EXP='{"scenario":"stale","status":"verified","gate_exit":1}' ;;
  slowrestore) T="sqlite-notes"; EXP='{"scenario":"slowrestore","status":"verified","gate_exit":1}' ;;
  nocanary)    T="sqlite-nocanary"; EXP='{"scenario":"nocanary","status":"unverified","gate_exit":1}' ;;
  *) echo "unknown scenario"; exit 3 ;;
esac
echo "$EXP" > "$O/expected.json"
echo "$T" | tr ' ' ',' > "$O/targets.list"
pat() { case "$1" in pg-orders) echo 'orders-*.dump';; sqlite-notes) echo 'notes-*.db';; files-tar) echo 'files-*.tar.gz';; sqlite-nocanary) echo 'nocanary-*.db';; esac; }
for t in $T; do
  src="$(ls -1 demo/backups/$t/$(pat $t) | sort | tail -1)"; d="$O/backups/$t"; mkdir -p "$d"
  cp "$src" "$d/"; f="$d/$(basename "$src")"
  ( cd "$d" && sha256sum "$(basename "$f")" > SHA256SUMS )
  case "$S" in
    bitflip)   python3 -c 'import sys; p=sys.argv[1]; b=bytearray(open(p,"rb").read()); b[len(b)//2]^=1; open(p,"wb").write(b)' "$f"; cp "$(dirname "$src")/SHA256SUMS" "$d/SHA256SUMS" ;;
    truncated) truncate -s "$(( $(stat -c %s "$f") / 2 ))" "$f"; cp "$(dirname "$src")/SHA256SUMS" "$d/SHA256SUMS" ;;
    emptyvalid) rm -f "$f"; python3 - "$src" "$f" <<'PY'
import sqlite3, sys
src, dst = sys.argv[1], sys.argv[2]
c = sqlite3.connect("file:%s?mode=ro" % src, uri=True)
sch = [r[0] for r in c.execute("select sql from sqlite_master where sql is not null and name not like 'sqlite_%'")]
e = sqlite3.connect(dst)
for s in sch: e.execute(s)
e.commit()
PY
      ( cd "$d" && sha256sum "$(basename "$f")" > SHA256SUMS ) ;;
  esac
done
sed "s#dir: demo/backups/#dir: $O/backups/#; s/min_copies: 3/min_copies: 1/" configs/targets.yaml > "$O/targets.yaml"
[ "$S" = slowrestore ] && sed -i 's/rto: 60s/rto: 1ms/' "$O/targets.yaml"
[ "$S" = stale ] && sed -i 's/rpo: 2h/rpo: 1ms/' "$O/targets.yaml"
true
echo "scenario $S ready in $O"
