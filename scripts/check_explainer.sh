#!/usr/bin/env bash
#
# check_explainer.sh — prove that the figures printed in the explainer are the
# figures this program produces.
#
# A page that shows a worked example is only worth reading while the example is
# still true. So every figure in explainer/index.html that is meant to be
# reproducible carries a data-repro attribute naming what produces it, and this
# script starts the real server against the demo seed, asks the API for each of
# those things, and compares.
#
# Nothing here re-implements the tracer: every expected value is read back out of
# the running service, so a change in the Go code shows up as a mismatch rather
# than being quietly mirrored.
#
# The data-repro key forms:
#
#   corpus:active                   how many constructs are in use
#   corpus:total                    how many the corpus carries in all
#   construct:<code>:tier           that row's tier, as the number 1 to 4
#   construct:<code>:disposition    followed, declined or terminal
#   construct:<code>:title          the row's own words for the construct
#   setting:<key>:value             one operational setting's value
#   trace:<ref>:downstream          how many formulas are downstream
#   trace:<ref>:unfollowed          how many constructs were not followed
#   trace:<ref>:terminals           how many end points sit on the answer
#   trace:<ref>:hidden              how many of the unfollowed could hide a chain
#   trace:<ref>:formulas            how many formula cells the workbook holds
#   trace:<ref>:sheets              how many sheets it holds
#   trace:<ref>:selection           the cells that trace answered about
#   trace:<ref>:f<N>:cell           the Nth finding's location
#   trace:<ref>:f<N>:code           the Nth finding's construct code
#   trace:<ref>:f<N>:kind           unfollowed, downstream or terminal
#   trace:<ref>:f<N>:depth          how many steps from the selection it is
#   trace:<ref>:f<N>:detail         what was found there
#   trace:<ref>:f<N>:evidence       the literal text it was read out of
#   trace:<ref>:f<N>:part           the part of the file it was read from
#
# Usage:
#   scripts/check_explainer.sh [--db PATH]
#
# With no --db it makes a throwaway SQLite file in a temporary directory and
# removes it again, so this needs nothing installed and nothing running. The
# database is migrated, reference-seeded and demo-seeded by the server itself,
# so an empty file (or no file at all) is the expected input.

set -euo pipefail

ROOT=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)
cd "$ROOT"

DB_PATH=""
while [ $# -gt 0 ]; do
  case "$1" in
    --db)   DB_PATH="${2:?--db needs a path}"; shift 2 ;;
    --db=*) DB_PATH="${1#*=}"; shift ;;
    *) echo "check_explainer.sh: unknown argument $1" >&2; exit 2 ;;
  esac
done

PAGE="explainer/index.html"
[ -f "$PAGE" ] || { echo "check_explainer.sh: $PAGE does not exist" >&2; exit 1; }

WORK=$(mktemp -d "${TMPDIR:-/tmp}/check-explainer-XXXXXX")
[ -n "$DB_PATH" ] || DB_PATH="$WORK/explainer.db"
SERVER_PID=""
cleanup() {
  [ -n "$SERVER_PID" ] && kill "$SERVER_PID" >/dev/null 2>&1
  [ -n "$SERVER_PID" ] && wait "$SERVER_PID" >/dev/null 2>&1
  rm -rf "$WORK"
  return 0
}
trap cleanup EXIT

echo "==> building the server"
go build -o "$WORK/server" ./backend/cmd/server

PORT=$(python3 -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1]);s.close()')

echo "==> starting it against the demo seed on port $PORT, database $DB_PATH"
"$WORK/server" --addr "127.0.0.1:${PORT}" --db "$DB_PATH" --seed=demo >"$WORK/server.log" 2>&1 &
SERVER_PID=$!

UP=0
for _ in $(seq 1 60); do
  if ! kill -0 "$SERVER_PID" 2>/dev/null; then break; fi
  if curl -fsS "http://127.0.0.1:${PORT}/api/health" >/dev/null 2>&1; then UP=1; break; fi
  sleep 0.5
done
if [ "$UP" != 1 ]; then
  echo "check_explainer.sh: the server never came up" >&2
  sed 's/^/    /' "$WORK/server.log" >&2
  exit 1
fi

echo "==> comparing every data-repro figure on $PAGE"
python3 - "$PAGE" "http://127.0.0.1:${PORT}" <<'PY'
import json, re, sys, urllib.request
from html.parser import HTMLParser

page_path, base = sys.argv[1], sys.argv[2]


def get(path):
    with urllib.request.urlopen(base + path, timeout=15) as resp:
        return json.load(resp)


class ReproReader(HTMLParser):
    """Collects (key, text) for every element carrying data-repro."""

    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.stack = []
        self.found = []

    def handle_starttag(self, tag, attrs):
        a = dict(attrs)
        if tag in ("br", "img", "hr", "meta", "link", "input"):
            return
        self.stack.append({"tag": tag, "key": a.get("data-repro"), "text": []})

    def handle_endtag(self, tag):
        for i in range(len(self.stack) - 1, -1, -1):
            if self.stack[i]["tag"] == tag:
                done = self.stack.pop(i)
                text = "".join(done["text"])
                for parent in self.stack:
                    parent["text"].append(text)
                if done["key"]:
                    self.found.append((done["key"].strip(), " ".join(text.split())))
                break

    def handle_data(self, data):
        if self.stack:
            self.stack[-1]["text"].append(data)


def normalise(value):
    """Compare on the visible characters, ignoring the spacing around them."""
    return " ".join(str(value).split())


constructs = {c["code"]: c for c in get("/api/constructs?includeInactive=true")["constructs"]}
active = [c for c in constructs.values() if c["active"]]
settings = {s["key"]: s for s in get("/api/settings")["settings"]}

traces = {}
for summary in get("/api/traces?limit=500")["traces"]:
    traces[summary["reference"]] = get("/api/traces/%d" % summary["id"])


def resolve(key):
    """The live figure for one data-repro key, or a reason it has none."""
    parts = key.split(":")

    if parts == ["corpus", "active"]:
        return str(len(active)), None
    if parts == ["corpus", "total"]:
        return str(len(constructs)), None

    if parts[0] == "construct" and len(parts) == 3:
        row = constructs.get(parts[1])
        if row is None:
            return None, "no construct with the code %r" % parts[1]
        field = {
            "tier": "tier",
            "disposition": "disposition",
            "title": "title",
        }.get(parts[2])
        if field is None:
            return None, "unknown construct field %r" % parts[2]
        return str(row[field]), None

    if parts[0] == "setting" and len(parts) == 3 and parts[2] == "value":
        row = settings.get(parts[1])
        if row is None:
            return None, "no setting with the key %r" % parts[1]
        return str(row["valueInt"]), None

    if parts[0] == "trace" and len(parts) >= 3:
        trace = traces.get(parts[1])
        if trace is None:
            return None, "no saved trace with the reference %r" % parts[1]
        if len(parts) == 3:
            field = {
                "downstream": "downstreamCount",
                "unfollowed": "unfollowedCount",
                "terminals": "terminalCount",
                "hidden": "hiddenCount",
                "formulas": "formulaCount",
                "sheets": "sheetCount",
                "selection": "selection",
                "workbook": "workbookName",
            }.get(parts[2])
            if field is None:
                return None, "unknown trace field %r" % parts[2]
            return str(trace[field]), None
        if len(parts) == 4 and re.fullmatch(r"f\d+", parts[2]):
            n = int(parts[2][1:])
            findings = trace["findings"]
            if n < 1 or n > len(findings):
                return None, "trace %s has no finding %d" % (parts[1], n)
            found = findings[n - 1]
            field = {
                "cell": "location",
                "code": "constructCode",
                "kind": "kind",
                "depth": "depth",
                "detail": "detail",
                "evidence": "evidence",
                "part": "part",
                "leavesOpen": "leavesOpen",
            }.get(parts[3])
            if field is None:
                return None, "unknown finding field %r" % parts[3]
            return str(found[field]), None

    return None, "the key names nothing this script knows how to look up"


with open(page_path, encoding="utf-8") as fh:
    reader = ReproReader()
    reader.feed(fh.read())

if not reader.found:
    print("no data-repro figure on the page: nothing has been reproduced")
    sys.exit(1)

bad = 0
for key, shown in reader.found:
    actual, why = resolve(key)
    if why is not None:
        print("FAIL  %-40s  %s" % (key, why))
        bad += 1
    elif normalise(shown) != normalise(actual):
        print("FAIL  %-40s  page says %r, the app produces %r" % (key, shown, actual))
        bad += 1
    else:
        print("ok    %-40s  %s" % (key, shown[:70]))

print("--- %d figure(s) checked, %d mismatched" % (len(reader.found), bad))
sys.exit(1 if bad else 0)
PY
