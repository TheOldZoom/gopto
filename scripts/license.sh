#!/usr/bin/env bash

set -e
REPO_ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$REPO_ROOT"

LICENSE_LINES=21
has_license() {
  local f="$1"
  [[ -f "$f" ]] || return 1
  [[ $(head -n1 "$f") == "/*" ]] || return 1
  [[ $(sed -n '2p' "$f") == *"Copyright © 2026 Zoom"* ]] || return 1
  [[ $(sed -n "${LICENSE_LINES}p" "$f") == "*/" ]] || return 1
  return 0
}

LICENSE_HEADER=$(cat <<'EOF'
/*
Copyright © 2026 Zoom theoldzoom@proton.me

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in
all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN
THE SOFTWARE.
*/
EOF
)

for f in $(find . -name '*.go'); do
  if has_license "$f"; then
    continue
  fi
  echo "Adding license header to $f"
  tmp=$(mktemp)
  printf '%s\n' "$LICENSE_HEADER" > "$tmp"
  cat "$f" >> "$tmp"
  mv "$tmp" "$f"
done
