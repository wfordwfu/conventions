#!/usr/bin/env bash
# check.sh: checks a commit message against version 1 of the commit convention (README.md here).
# Usage: check.sh [--types <file>] <message-file>
#   --types <file>  the type list a commits-types footer links to, as a local file.
#                   Without it, types come from types.yml next to this script.
# Exits 0 quietly when the message follows the convention. Otherwise prints each problem
# it finds and exits 1. Exits 2 when it's called wrong.
# Reads only local files and never uses the network: whatever runs it (a person, or a
# helper keeping a cached clone of this repo) fetches any linked list first.
# Written for bash 3.2, the version macOS ships.
set -u

here=$(cd "$(dirname "$0")" && pwd)

problems=0
problem() { echo "check.sh: $*" >&2; problems=$((problems + 1)); }

usage() {
  echo "usage: check.sh [--types <file>] <message-file>" >&2
  exit 2
}

types_file=""
while [ $# -gt 0 ]; do
  case $1 in
    --types) [ $# -ge 2 ] || usage; types_file=$2; shift 2 ;;
    -*) usage ;;
    *) break ;;
  esac
done
if [ $# -ne 1 ] || [ ! -r "$1" ]; then
  usage
fi

# Read the message the way git keeps it: skip comment lines, stop at the scissors line
# that `git commit --verbose` adds, and drop blank lines at the end.
lines=()
while IFS= read -r line || [ -n "$line" ]; do
  case $line in
    "# ------------------------ >8 ------------------------"*) break ;;
    "#"*) continue ;;
  esac
  lines+=("$line")
done < "$1"
while [ ${#lines[@]} -gt 0 ] && [ -z "${lines[${#lines[@]}-1]//[[:space:]]/}" ]; do
  unset "lines[${#lines[@]}-1]"
done

if [ ${#lines[@]} -eq 0 ]; then
  problem "the message is empty"
  exit 1
fi

# Messages git writes itself are outside the convention (see README.md): merges, and the
# fixup!/squash!/amend! commits that are folded into an earlier commit before pushing.
exempt_re='^(Merge (branch|branches|remote-tracking branch|tag|commit|pull request) |(fixup|squash|amend)! )'
if [[ ${lines[0]} =~ $exempt_re ]]; then
  exit 0
fi

# Header: type(scope)!: description, with the scope and ! optional.
header=${lines[0]}
type=""
header_re='^([a-z]+)(\([^()]+\))?(!)?: (.*)$'
if [[ $header =~ $header_re ]]; then
  type=${BASH_REMATCH[1]}
  description=${BASH_REMATCH[4]}
  if [ -z "${description//[[:space:]]/}" ]; then
    problem "the first line has no description after the colon: $header"
  fi
else
  problem "the first line isn't 'type(scope): description' (scope optional): $header"
fi

# Body: anything after the header starts after a blank line.
if [ ${#lines[@]} -gt 1 ] && [ -n "${lines[1]}" ]; then
  problem "the second line must be blank, to separate the first line from the rest: ${lines[1]}"
fi

# Footers: the last paragraph, after a blank line, made of key: value lines.
last_blank=0
i=1
while [ $i -lt ${#lines[@]} ]; do
  [ -z "${lines[$i]}" ] && last_blank=$i
  i=$((i + 1))
done

convention=""
types_url=""
footer_re='^([A-Za-z0-9-]+): (.+)$'
if [ $last_blank -gt 0 ]; then
  bad=()
  found=0
  i=$((last_blank + 1))
  while [ $i -lt ${#lines[@]} ]; do
    if [[ ${lines[$i]} =~ $footer_re ]]; then
      found=$((found + 1))
      case ${BASH_REMATCH[1]} in
        commits-convention) convention=${BASH_REMATCH[2]} ;;
        commits-types) types_url=${BASH_REMATCH[2]} ;;
      esac
    else
      bad+=("${lines[$i]}")
    fi
    i=$((i + 1))
  done
  if [ $found -gt 0 ]; then
    for line in ${bad[@]+"${bad[@]}"}; do
      problem "footer line isn't 'key: value': $line"
    done
  fi
fi

if [ -z "$convention" ]; then
  problem "missing the commits-convention footer, a link to the convention version this commit follows"
fi

# The list used must match the footers: a commits-types footer needs its list given
# with --types, and a list given with --types needs the footer that says so.
if [ -n "$types_url" ] && [ -z "$types_file" ]; then
  problem "the commits-types footer links a type list; give that list as a file with --types"
elif [ -z "$types_url" ] && [ -n "$types_file" ]; then
  problem "--types was given, but the message has no commits-types footer saying which list it uses"
fi

# Type: must be in the given list, or in types.yml next to this script.
if [ -n "$type" ]; then
  list=${types_file:-$here/types.yml}
  if [ ! -r "$list" ]; then
    problem "can't read the type list: $list"
  else
    keys=$(sed -nE 's/^[[:space:]]*-[[:space:]]+key:[[:space:]]*([^[:space:]#]+).*/\1/p' "$list")
    if [ -z "$keys" ]; then
      problem "no types found in $list"
    elif ! printf '%s\n' "$keys" | grep -qxF "$type"; then
      problem "'$type' isn't a type in $list"
    fi
  fi
fi

[ $problems -eq 0 ]
