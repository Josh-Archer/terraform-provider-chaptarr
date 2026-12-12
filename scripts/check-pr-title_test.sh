#!/usr/bin/env bash
# Offline tests for scripts/check-pr-title.sh.
set -euo pipefail
repo_root="$(git rev-parse --show-toplevel)"
# shellcheck source=scripts/check-pr-title.sh
source "${repo_root}/scripts/check-pr-title.sh"

failures=0
expect() {
  local want="$1" title="$2" got=reject
  check_pr_title "${title}" && got=accept
  if [[ "${got}" == "${want}" ]]; then
    echo "PASS ${want}: ${title}"
  else
    echo "FAIL expected ${want}, got ${got}: ${title}" >&2
    failures=$((failures + 1))
  fi
}

expect accept "fix: reject empty API key"
expect accept "feat(provider): add retry budget"
expect accept "feat(provider)!: require confirm_insecure_skip_verify"
expect accept "chore(deps): bump actions/setup-go from 7.0.0 to 7.1.0"
expect accept "ci: monitor Go vulnerabilities on a schedule"
expect reject "Require explicit confirmation to skip TLS verification (#149)"
expect reject "Fix: capitalized type"
expect reject "fix:no space"
expect reject "fix: "
expect reject "feature: unknown type"
expect reject "fix(): empty scope"
expect reject ""

# End-to-end through the CLI entry point.
"${repo_root}/scripts/check-pr-title.sh" "fix: ok" >/dev/null || { echo "FAIL cli accept" >&2; failures=$((failures + 1)); }
if "${repo_root}/scripts/check-pr-title.sh" "bad title" >/dev/null 2>&1; then
  echo "FAIL cli reject" >&2; failures=$((failures + 1))
else echo "PASS cli reject"; fi
rc=0; "${repo_root}/scripts/check-pr-title.sh" >/dev/null 2>&1 || rc=$?
[[ "${rc}" == 2 ]] && echo "PASS cli usage exit 2" || { echo "FAIL cli usage rc=${rc}" >&2; failures=$((failures + 1)); }

[[ "${failures}" == 0 ]] || { echo "${failures} failure(s)" >&2; exit 1; }
echo "all PR title checks passed"
