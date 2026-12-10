#!/usr/bin/env bash
# Tests for check.sh: each good message passes, and each broken rule fails with a reason.
# check.sh reads only local files, so these tests need no network.
# Written for bash 3.2, the version macOS ships.
set -u

here=$(cd "$(dirname "$0")" && pwd)
check="$here/check.sh"
convention="https://github.com/wfordwfu/conventions/tree/main/git/commits/1"
custom="https://example.com/project/commits/types.yml"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failed=0

# A project's own type list, replacing the defaults: it has "feature" but no "fix".
cat > "$tmp/types.yml" <<'EOF'
types:
  - key: feature
    description: A new feature.
EOF

expect() {  # usage: expect pass|fail "<description>" [check.sh options] <<EOF message EOF
  local want=$1 desc=$2 got
  shift 2
  cat > "$tmp/msg"
  if "$check" "$@" "$tmp/msg" > "$tmp/out" 2>&1; then got=pass; else got=fail; fi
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

expect pass "type from a commits-types override" --types "$tmp/types.yml" <<EOF
feature: add something

commits-convention: $convention
commits-types: $custom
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

expect fail "default type not in the commits-types override" --types "$tmp/types.yml" <<EOF
fix: guard brew completions

commits-convention: $convention
commits-types: $custom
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

expect fail "commits-types without commits-convention" --types "$tmp/types.yml" <<EOF
feature: add something

commits-types: $custom
EOF

expect fail "footer without ': '" <<EOF
fix: guard brew completions

commits-convention $convention
EOF

# The list used must match the footers
expect fail "commits-types footer, but no list given" <<EOF
feature: add something

commits-convention: $convention
commits-types: $custom
EOF

expect fail "list given, but no commits-types footer" --types "$tmp/types.yml" <<EOF
feature: add something

commits-convention: $convention
EOF

expect fail "list given that doesn't exist" --types "$tmp/missing.yml" <<EOF
feature: add something

commits-convention: $convention
commits-types: $custom
EOF

# Messages git writes itself, which are outside the convention
expect pass "merge of a branch" <<EOF
Merge branch 'main' of github.com:wfordwfu/dotfiles
EOF

expect pass "merge of a remote-tracking branch" <<EOF
Merge remote-tracking branch 'origin/main'
EOF

expect pass "merge of a pull request" <<EOF
Merge pull request #12 from wfordwfu/topic

feat: add a thing
EOF

expect pass "fixup commit" <<EOF
fixup! feat(zsh): guard brew completions
EOF

expect pass "squash commit" <<EOF
squash! feat(zsh): guard brew completions

Folds in the test I forgot.
EOF

expect pass "amend commit" <<EOF
amend! feat(zsh): guard brew completions

feat(zsh): guard brew completions when brew is missing
EOF

expect fail "a message that only starts with Merge" <<EOF
Merge my changes

commits-convention: $convention
EOF

[ "$failed" -eq 0 ]
