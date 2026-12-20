# Use Diasso Scan from an AI agent

`diasso-scan mcp` runs the scanner as an MCP server over stdio. A coding agent can then answer "which AI vendors does this repo send data to?" or "fill the AI section of this questionnaire" from the scan, with `file:line` evidence, instead of grepping for SDK names.

The server reads files only. It never runs the scanned code, calls a vendor or opens a network connection, and it writes nothing to disk.

## Tools

| Tool | Returns |
|---|---|
| `scan_ai_vendors` | The inventory as JSON (`diasso.ai-inventory/v1`): providers with tier, models, regions and flags; findings with file and line. On a big repo it keeps the first findings that fit and says how many it left out. |
| `ai_subprocessor_table` | `AI-SUBPROCESSORS.md` as text: the subprocessor table, rows to confirm by hand, possible prompt logging, evidence per vendor. |
| `ai_questionnaire_draft` | `ai-questionnaire-draft.md` as text: draft answers to 31 AI questionnaire rows, each labelled with how much the code shows. |

Each tool takes an optional `path` (default: the project directory) and `ignore`, a list of shell globs to skip.

## Which folders it may read

`diasso-scan mcp DIR...` allows the folders you list. With no folders, it allows the directory the client starts it in, unless that is `/` or your home directory. If the client supports MCP roots (Claude Code and VS Code do), the folders it reports are allowed too. A `path` outside all of them is refused.

## Install the binary

```sh
go install github.com/diasso-dev/diasso-scan@latest
```

Or take a binary from [Releases](https://github.com/diasso-dev/diasso-scan/releases) and put it on your `PATH` ([install notes](install.md)). The configs below call `diasso-scan` by name.

## Claude Code

```sh
claude mcp add diasso-scan -- diasso-scan mcp
```

Or install the plugin, which adds the MCP server and a skill that tells Claude when to use it:

```
/plugin marketplace add diasso-dev/diasso-scan
/plugin install diasso-scan@diasso
```

## Cursor

`.cursor/mcp.json` in the project (or `~/.cursor/mcp.json` for all projects):

```json
{
  "mcpServers": {
    "diasso-scan": {
      "command": "diasso-scan",
      "args": ["mcp", "${workspaceFolder}"]
    }
  }
}
```

Optional rule, so Cursor reaches for the scanner on these questions:

```sh
mkdir -p .cursor/rules
curl -fsSL -o .cursor/rules/diasso-scan.mdc https://raw.githubusercontent.com/diasso-dev/diasso-scan/main/docs/cursor-rule.mdc
```

## VS Code (Copilot agent mode)

`.vscode/mcp.json`:

```json
{
  "servers": {
    "diasso-scan": {
      "type": "stdio",
      "command": "diasso-scan",
      "args": ["mcp", "${workspaceFolder}"]
    }
  }
}
```

## Codex CLI

```sh
codex mcp add diasso-scan -- diasso-scan mcp
```

## Claude Desktop

Download `diasso-scan-VERSION.mcpb` from [Releases](https://github.com/diasso-dev/diasso-scan/releases) and open it. Claude Desktop asks which folders the scanner may read. The bundle carries the binaries for macOS, Linux and Windows.

## Any other MCP client

Command `diasso-scan`, arguments `mcp` and the repo folder, transport stdio. The server is also listed in the [MCP Registry](https://registry.modelcontextprotocol.io) as `io.github.diasso-dev/diasso-scan`.

## AGENTS.md snippet

For agents that read `AGENTS.md` (Codex, Cursor, Copilot and others), add this to the repo's `AGENTS.md`:

```markdown
## AI vendors and subprocessors

To answer which AI or LLM vendors this code sends data to, list AI subprocessors, or draft the
AI section of a security questionnaire, run `diasso-scan . --out /tmp/diasso-scan` (or call the
diasso-scan MCP tools) and work from `AI-SUBPROCESSORS.md` and `ai-questionnaire-draft.md`.
Only "called in code" vendors are subprocessors; the other tiers are for a person to confirm.
Install: `go install github.com/diasso-dev/diasso-scan@latest`.
```

## Try it by hand

```sh
printf '%s\n' \
  '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"sh","version":"0"}}}' \
  '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"ai_subprocessor_table","arguments":{}}}' \
  | diasso-scan mcp .
```
