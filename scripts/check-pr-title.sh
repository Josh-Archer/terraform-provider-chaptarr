#!/usr/bin/env bash
# Validates that a pull request title is a Conventional Commit, because release-please
# builds the CHANGELOG and version bumps from squash-merge titles. A non-conforming
# title is silently dropped from release notes (see #152).
#
# Usage: scripts/check-pr-title.sh "<title>"   (or PR_TITLE=... scripts/check-pr-title.sh)
set -euo pipefail

allowed_types="feat|fix|perf|revert|docs|style|refactor|test|build|ci|chore"
pattern="^(${allowed_types})(\\([a-zA-Z0-9._/ -]+\\))?!?: [^[:space:]].*$"

check_pr_title() {
  local title="$1"
  [[ "${title}" =~ ${pattern} ]]
}

main() {
  local title="${1-${PR_TITLE-}}"
  if [[ -z "${title}" ]]; then
    echo "usage: $0 \"<pull request title>\"" >&2
    return 2
  fi
  if check_pr_title "${title}"; then
    echo "OK: '${title}' is a valid Conventional Commit title"
    return 0
  fi
  cat >&2 <<MSG
::error title=Invalid PR title::'${title}' is not a Conventional Commit title.
Expected: <type>[(scope)][!]: <description>
Allowed types: ${allowed_types//|/, }
Examples: 'fix: reject empty API key', 'feat(provider)!: require confirm_insecure_skip_verify'
Titles that do not follow this format are omitted from the CHANGELOG and do not
trigger a release.
MSG
  return 1
}

if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
  main "$@"
fi
