import type { Plugin } from "@opencode-ai/plugin"

/**
 * Keeps coding agents honest about lint findings. Mirrors the Claude Code
 * hooks in .claude/settings.json; both use the shared scripts in
 * .agents/hooks/, which follow Claude Code's exit code conventions
 * (0 = ok, 1 = could not run, 2 = blocked, with the reason on stderr).
 *
 * - Before a file edit: blocks edits that add new //nolint directives to Go
 *   files (.agents/hooks/no-nolint.sh).
 * - When a session goes idle (the agent has finished its work): runs
 *   golangci-lint and feeds any findings back into the session, so the agent
 *   fixes them before handing back to the user
 *   (.agents/hooks/golangci-lint.sh).
 */
export const GolangciLintPlugin: Plugin = async ({ client, $, worktree }) => {
  const hooks = `${worktree}/.agents/hooks`

  return {
    "tool.execute.before": async (input, output) => {
      const payload = toClaudePayload(input.tool, output.args)
      if (!payload) {
        return
      }

      const result = await $`${hooks}/no-nolint.sh < ${new Response(JSON.stringify(payload))}`
        .cwd(worktree)
        .nothrow()
        .quiet()

      if (result.exitCode === 2) {
        throw new Error(result.stderr.toString().trim())
      }
    },

    event: async ({ event }) => {
      if (event.type !== "session.idle") {
        return
      }

      const sessionID = event.properties.sessionID

      // Subagent sessions report back to their parent; only lint once the
      // top-level agent is done.
      const session = await client.session.get({ path: { id: sessionID } })
      if (session.data?.parentID) {
        return
      }

      const result = await $`${hooks}/golangci-lint.sh`.cwd(worktree).nothrow().quiet()
      const message = result.stderr.toString().trim()

      if (result.exitCode === 2) {
        await client.session.promptAsync({
          path: { id: sessionID },
          body: { parts: [{ type: "text", text: message }] },
        })
      } else if (result.exitCode !== 0) {
        await client.tui.showToast({
          body: { title: "golangci-lint", message, variant: "warning" },
        })
      }
    },
  }
}

/**
 * Translates OpenCode's file-editing tool arguments into the Claude Code
 * PreToolUse payload that .agents/hooks/no-nolint.sh expects. Newer OpenCode
 * versions name the file argument `path`, older ones `filePath`.
 */
function toClaudePayload(tool: string, args: any) {
  const file_path = args?.path ?? args?.filePath

  switch (tool) {
    case "edit":
      return {
        tool_name: "Edit",
        tool_input: { file_path, old_string: args?.oldString, new_string: args?.newString },
      }
    case "write":
      return { tool_name: "Write", tool_input: { file_path, content: args?.content } }
    case "patch":
    case "apply_patch":
      return { tool_name: "Patch", tool_input: { patch_text: args?.patchText } }
    default:
      return undefined
  }
}
