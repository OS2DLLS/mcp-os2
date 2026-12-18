# os2mcp — MCP server for OS/2 knowledge

A Go MCP server (stdio, JSON-RPC) bundling knowledge about

- building an OS/2 EMX/Qt 6 cross-compilation environment from the
  [OS2DLLS](https://github.com/OS2DLLS) repositories,
- CMake cross-builds, runtime DLLs and common pitfalls,
- WarpIN/WPI packaging directly on Linux,
- OS/2 APIs: real declarations from the installed Toolkit and kLIBC headers,
  plus the offline IBM reference books.

The server uses **only the Go standard library**; no modules are downloaded
and no Nix packages are installed.

## Build

```sh
cd /data/mcp
go build -o os2mcp .
go test ./...
```

## Connecting a client

Example MCP client configuration (JSON):

```json
{
  "mcpServers": {
    "os2": {
      "command": "/data/mcp/os2mcp",
      "args": []
    }
  }
}
```

The server communicates over stdin/stdout; diagnostics go to stderr.

## Tools

| Tool | Purpose |
|---|---|
| `os2_skill_list` | list all bundled skills |
| `os2_skill_get` | return one complete skill (`skill`) |
| `os2_search` | full-text search across all skills (`query`, `limit`) |
| `os2_cross_build_plan` | commands for `clone`, `shell`, `bootstrap`, `app`, `verify` or `all` |
| `warpin_guide` | WPI format, WIS scripts, dependencies, verification, SDK exclusion |
| `os2_api_lookup` | search API declarations in the OS/2 Toolkit and kLIBC headers (`query`, `limit`, `header_root`) |
| `os2_api_docs` | find the matching offline IBM Toolkit reference book (`query`, `limit`) |

## Resources and prompts

- Resources: `os2://skill/<id>`, `os2://api/families`, `os2://api/books`, `os2://environment`
- Prompts: `os2-cross-build`, `os2-warpin-package`, `os2-api-research`

## Bundled skills

`cmake-build-os2`, `cross-compile-setup`, `os2-api-map`, `os2-systray`,
`runtime-dlls`, `toolchain-pitfalls`, `warpin-wpi`, `warpin-linux-tool`. Use
`os2_skill_list` and `os2_skill_get` to read them from any MCP client.

## API index

`os2_api_lookup` searches, by default:

- `/data/os2tk45/h` (OS/2 Developers Toolkit 4.5, 393 headers),
- `/data/os2emx/i686-pc-os2-emx/include` (kLIBC/EMX).

Pass `header_root` to add another header directory. Each result contains the
function name, signature, header file and line number, so answers can be traced
back to real declarations. The official OS/2 Toolkit documentation is available
offline as INF/HTML books in `/data/os2tk45/book` and is indexed by
`os2_api_docs`. Online references are linked from the skills, but are not
required for the tools above.

## Example request

```json
{"jsonrpc":"2.0","id":1,"method":"tools/call",
 "params":{"name":"os2_api_lookup","arguments":{"query":"DosOpen","limit":5}}}
```
