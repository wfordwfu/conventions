#!/usr/bin/env bash
# Tests for check.sh: each good message passes, and each broken rule fails with a reason.
# Links use file:// to this folder, so it tests local changes and needs no network.
# Written for bash 3.2, the version macOS ships.
set -u

here=$(cd "$(dirname "$0")" && pwd)
check="$here/check.sh"
convention="file://$here"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failed=0

# A project's own type list, replacing the defaults: it has "feature" but no "fix".
cat > "$tmp/types.yml" <<'EOF'
types:
  - key: feature
    description: A new feature.
EOF

expect() {  # usage: expect pass|fail "<description>" <<EOF message EOF
  local want=$1 desc=$2 got
  cat > "$tmp/msg"
  if "$check" "$tmp/msg" > "$tmp/out" 2>&1; then got=pass; else got=fail; fi
  if [ "$got" = fail ] && [ ! -s "$tmp/out" ]; then got="fail with no reason"; fi
  if [ "$got" = "$want" ]; then
    echo "$desc -> OK"
  else
    echo "$desc -> FAIL (expected $want, got $got)"
    sed 's/^/  /' "$tmp/out"
    failed=$((failed + 1))
  fi
}

# Good messages
expect pass "type, scope and footer" <<EOF
fix(zsh): guard brew completions when brew is missing

commits-convention: $convention
EOF

expect pass "no scope, with a body" <<EOF
docs: add commit guide

Explains the parts of a commit message.

commits-convention: $convention
EOF

expect pass "breaking change marker" <<EOF
feat!: drop the old option

commits-convention: $convention
EOF

expect pass "type from a commits-types override" <<EOF
feature: add something

commits-convention: $convention
commits-types: file://$tmp/types.yml
EOF

# Header
expect fail "missing colon after the scope" <<EOF
docs(commits) clarify commit elements

commits-convention: $convention
EOF

expect fail "empty description" <<EOF
fix:

commits-convention: $convention
EOF

expect fail "type not in the convention's list" <<EOF
feature: add something

commits-convention: $convention
EOF

expect fail "default type not in the commits-types override" <<EOF
fix: guard brew completions

commits-convention: $convention
commits-types: file://$tmp/types.yml
EOF

# Body
expect fail "no blank line after the header" <<EOF
fix: guard brew completions
commits-convention: $convention
EOF

# Footers
expect fail "no footers" <<EOF
fix: guard brew completions
EOF

expect fail "commits-types without commits-convention" <<EOF
feature: add something

commits-types: file://$tmp/types.yml
EOF

expect fail "commits-convention links a version that doesn't exist" <<EOF
fix: guard brew completions

commits-convention: file://$here/../9
EOF

expect fail "footer without ': '" <<EOF
fix: guard brew completions

commits-convention $convention
EOF

[ "$failed" -eq 0 ]
