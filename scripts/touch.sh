#!/bin/sh
# Simulate an edit by rewriting the "// devloop:touch" marker line at the end of
# a file. The line is replaced, never appended, so the file never grows. Each
# run writes a new value (time and PID), so even two runs in the same second
# change the content.
#
#   scripts/touch.sh FILE           stamp the marker
#   scripts/touch.sh --reset FILE   put the bare marker back
set -eu
cd "$(dirname "$0")/.."
value=" $(date +%s).$$"
if [ "${1:-}" = "--reset" ]; then value=""; shift; fi
[ $# -eq 1 ] || { echo "usage: $0 [--reset] FILE" >&2; exit 2; }
f=$1
grep -q '^// devloop:touch' "$f" || { echo "$f has no // devloop:touch marker" >&2; exit 1; }
tmp=$(mktemp)
grep -v '^// devloop:touch' "$f" > "$tmp"
echo "// devloop:touch$value" >> "$tmp"
cat "$tmp" > "$f"   # write in place (same inode) so file watchers see a normal edit
rm -f "$tmp"
