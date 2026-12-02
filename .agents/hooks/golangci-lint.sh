#!/usr/bin/env bash
#
# Runs golangci-lint when a coding agent has finished its work, so that lint
# findings are handed back to the agent to fix instead of surfacing in CI.
#
# Used by:
#   - the Claude Code Stop hook in .claude/settings.json
#   - the OpenCode plugin in .opencode/plugins/golangci-lint.ts
#
# Exit codes (following Claude Code's hook conventions):
#   0  no Go changes to lint, or lint passed
#   1  golangci-lint could not run (not installed, crashed, ...); reported to
#      the user, but does not send the agent back to work
#   2  lint findings or newly added //nolint directives; the output on stderr
#      is fed back to the agent

set -uo pipefail

cd "$(dirname "$0")/../.." || exit 1

# Only lint when Go code changed on this branch: committed since branching off
# the default branch, staged, unstaged, or untracked.
base=$(git merge-base HEAD origin/HEAD 2>/dev/null ||
	git merge-base HEAD origin/master 2>/dev/null ||
	git rev-parse HEAD)

changed=$(
	git diff --name-only "$base" -- '*.go' go.mod go.sum .golangci.yml
	git ls-files --others --exclude-standard -- '*.go'
)

if [ -z "$changed" ]; then
	exit 0
fi

# Catch //nolint directives that slipped past the edit-time guard
# (.agents/hooks/no-nolint.sh), e.g. because they were written with a shell
# command. The directives exempting functions that predate the gocognit rule
# carry a fixed comment and are allowed.
nolint='//[[:space:]]*nolint'
baseline='pre-existing; split up when touched'

added_nolint=$(
	git diff -U0 "$base" -- '*.go' |
		awk -v re="$nolint" '/^\+\+\+ b\// { f = substr($0, 7) } /^\+[^+]/ && $0 ~ re { print f ": " substr($0, 2) }'
	git ls-files --others --exclude-standard -- '*.go' | while read -r f; do
		grep -HE "$nolint" "$f"
	done
)
added_nolint=$(grep -vF "$baseline" <<<"$added_nolint")

if [ -n "$added_nolint" ]; then
	{
		echo "Your changes add //nolint directives, which is not allowed in this repository."
		echo "Remove them and fix the underlying lint findings instead"
		echo "(for gocognit: split the function into smaller helpers)."
		echo "If you are convinced a directive is unavoidable, stop and ask the user to add it."
		echo
		echo "$added_nolint"
	} >&2
	exit 2
fi

if ! command -v golangci-lint >/dev/null 2>&1; then
	echo "golangci-lint is not installed; skipping the lint check." >&2
	exit 1
fi

output=$(golangci-lint run ./... 2>&1)
status=$?

case $status in
0)
	exit 0
	;;
1)
	{
		echo "golangci-lint reported issues. Fix all of them before finishing your work."
		echo "Functions flagged by gocognit must be split into smaller helpers;"
		echo "do not add new //nolint directives to silence the linter."
		echo
		echo "$output"
	} >&2
	exit 2
	;;
*)
	{
		echo "golangci-lint failed to run (exit code $status):"
		echo "$output" | tail -n 20
	} >&2
	exit 1
	;;
esac
