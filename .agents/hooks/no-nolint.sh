#!/usr/bin/env bash
#
# Blocks file edits by coding agents that add new //nolint directives to Go
# files. Agents should fix the underlying lint finding instead of silencing
# the linter. Keeping or removing existing directives is allowed.
#
# Reads a Claude Code PreToolUse payload on stdin:
#   {"tool_name": "Edit",      "tool_input": {"file_path", "old_string", "new_string"}}
#   {"tool_name": "MultiEdit", "tool_input": {"file_path", "edits": [{"old_string", "new_string"}]}}
#   {"tool_name": "Write",     "tool_input": {"file_path", "content"}}
#   {"tool_name": "Patch",     "tool_input": {"patch_text"}}   (OpenCode only)
#
# Used by:
#   - the Claude Code PreToolUse hook in .claude/settings.json
#   - the OpenCode plugin in .opencode/plugins/golangci-lint.ts, which
#     translates its own tool arguments into the payload above
#
# Exit codes (following Claude Code's hook conventions):
#   0  edit allowed
#   2  edit blocked; the message on stderr is fed back to the agent

set -uo pipefail

nolint='//[[:space:]]*nolint'

# Number of lines containing a //nolint directive.
count() {
	grep -cE "$nolint"
}

input=$(cat)
tool=$(jq -r '.tool_name // empty' <<<"$input")
file=$(jq -r '.tool_input.file_path // empty' <<<"$input")

case $tool in
Edit)
	before=$(jq -r '.tool_input.old_string // ""' <<<"$input" | count)
	after=$(jq -r '.tool_input.new_string // ""' <<<"$input" | count)
	;;
MultiEdit)
	before=$(jq -r '[.tool_input.edits[]?.old_string // ""] | join("\n")' <<<"$input" | count)
	after=$(jq -r '[.tool_input.edits[]?.new_string // ""] | join("\n")' <<<"$input" | count)
	;;
Write)
	if [ -f "$file" ]; then
		before=$(count <"$file")
	else
		before=0
	fi
	after=$(jq -r '.tool_input.content // ""' <<<"$input" | count)
	;;
Patch)
	# Only look at the sections of the patch that change Go files.
	patch=$(jq -r '.tool_input.patch_text // ""' <<<"$input" |
		awk '/^\*\*\* (Add|Update|Delete) File: / { go = ($0 ~ /\.go$/); next } go')
	before=$(grep -E '^-' <<<"$patch" | count)
	after=$(grep -E '^\+' <<<"$patch" | count)
	file="(patch)"
	;;
*)
	exit 0
	;;
esac

case $file in
*.go | "(patch)") ;;
*) exit 0 ;;
esac

if [ "$after" -gt "$before" ]; then
	{
		echo "Adding //nolint directives is not allowed in this repository."
		echo "Fix the underlying lint finding instead."
		echo "If you are convinced a directive is unavoidable, stop and ask the user to add it."
	} >&2
	exit 2
fi

exit 0
