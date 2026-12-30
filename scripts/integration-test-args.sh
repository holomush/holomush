#!/usr/bin/env bash
# SPDX-License-Identifier: Apache-2.0
# Copyright 2026 HoloMUSH Contributors
#
# Usage: integration-test-args.sh <package pattern>...
#
# Prints the `go test` arguments that select the integration tests of the
# packages, one argument on each line: a -run filter, then the packages. Go has
# no flag for "only the tests behind a build tag". A test counts as an
# integration test if its file is in the build only with -tags=integration.
#
# The -run filter applies to all the packages. If a unit test has the name of
# an integration test in another selected package, the unit test runs too.
set -euo pipefail

none() {
  echo "integration-test-args: no integration tests in: $*" >&2
  exit 1
}

format='{{range .TestGoFiles}}{{$.ImportPath}}{{"\t"}}{{$.Dir}}/{{.}}{{"\n"}}{{end}}{{range .XTestGoFiles}}{{$.ImportPath}}{{"\t"}}{{$.Dir}}/{{.}}{{"\n"}}{{end}}'

# -e: without the tag, a package that has only tagged files is an error.
untagged="$(go list -e -f "$format" "$@" | sort)"
with_tag="$(go list -tags=integration -f "$format" "$@" | sort)"
tagged="$(comm -13 <(printf '%s\n' "$untagged") <(printf '%s\n' "$with_tag"))"
[ -n "$tagged" ] || none "$@"

# The specs of a tagged Ginkgo file run through the one test that calls
# RunSpecs. Select that test even if its own file has no tag.
names="$(
  awk -F '\t' '
    FNR == NR { file[$2]; package[$1]; next }
    $1 in package {
      selected = $2 in file
      count = 0
      while ((status = (getline line < $2)) > 0) {
        if (line ~ /RunSpecs\(/) selected = 1
        if (match(line, /^func (Test|Example|Fuzz)[^(]*/)) found[count++] = substr(line, 6, RLENGTH - 5)
      }
      if (status < 0) {
        print "integration-test-args: cannot read " $2 > "/dev/stderr"
        exit 1
      }
      close($2)
      if (selected) for (i = 0; i < count; i++) print found[i]
    }
  ' <(printf '%s\n' "$tagged") <(printf '%s\n' "$with_tag") | sort -u
)"
[ -n "$names" ] || none "$@"

printf -- '-run=^(%s)$\n' "$(paste -s -d '|' - <<<"$names")"
cut -f1 <<<"$tagged" | sort -u
