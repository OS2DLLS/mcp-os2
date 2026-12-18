# os2mcp — MCP server for OS/2 knowledge

A Go MCP server (stdio, JSON-RPC) bundling knowledge about

- building an OS/2 EMX/Qt 6 cross-compilation environment from the
  [OS2DLLS](https://github.com/OS2DLLS) repositories,
- CMake cross-builds, runtime DLLs and common pitfalls,
- WarpIN/WPI packaging directly on Linux,
- OS/2 APIs: a **verified, source-tagged reference embedded in the binary**
  (53 documents from `claude-os2-toolkit`, MIT), plus real declarations from
  installed Toolkit/kLIBC headers when those are present.

The server uses **only the Go standard library**; no modules are downloaded
and no Nix packages are installed.

## Build

```sh
cd /data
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
| `os2_skill_get` | return one skill (`skill`), optionally one `section` heading of a large reference doc |
| `os2_search` | full-text search (`query`, `limit`, `scope`: `all`, `skill`, `reference`) |
| `os2_cross_build_plan` | commands for `clone`, `shell`, `bootstrap`, `app`, `verify` or `all` |
| `warpin_guide` | WPI format, WIS scripts, dependencies, verification, SDK exclusion |
| `os2_api_lookup` | search API declarations in the OS/2 Toolkit and kLIBC headers (`query`, `limit`, `header_root`) |
| `os2_api_docs` | find the matching offline IBM Toolkit reference book (`query`, `limit`, `book_root`); reports `available` per book |
| `os2_environment` | probe header roots, Toolkit books and the target prefix; report what actually exists |

## Resources and prompts

- Resources: `os2://skill/<id>`, `os2://api/families`, `os2://api/books`,
  `os2://environment`, `os2://reference/index`
- Prompts: `os2-cross-build`, `os2-warpin-package`, `os2-api-research`,
  `os2-environment-check`, `os2-api-reference`

## Bundled skills

`cmake-build-os2`, `cross-compile-setup`, `os2-api-map`, `os2-systray`,
`runtime-dlls`, `toolchain-pitfalls`, `warpin-wpi`, `warpin-linux-tool`, plus
`api-reference-router` and the embedded `ref-*` API documents (see
`os2://reference/index`). Use `os2_skill_list` and `os2_skill_get` to read them
from any MCP client.

## API index

`os2_api_lookup` searches, by default:

- `/data/os2tk45/h` (OS/2 Developers Toolkit 4.5 headers),
- `/data/os2emx/i686-pc-os2-emx/include` (kLIBC/EMX).

Pass `header_root` to add another header directory, or set
`OS2MCP_HEADER_ROOTS` to replace the defaults (colon- or semicolon-separated).
Each result contains the
function name, signature, header file and line number, so answers can be traced
back to real declarations. The official OS/2 Toolkit documentation is available
offline as INF/HTML books in `/data/os2tk45/book` and is indexed by
`os2_api_docs`. Online references are linked from the skills, but are not
required for the tools above. The verified API corpus in `os2ref/` is compiled
into the binary via `go:embed`, so answering an OS/2 API question needs no
network, no clone of `claude-os2-toolkit` and no installed INF books. Each
fact in it carries a provenance tag (`[DOC-IBM]`, `[OBS-RE]`, `[OBS]`, `[INF]`,
`[SRC]`); cite the `ref-*` document and keep the tag.

None of these paths is guaranteed to exist: a fresh checkout of this repo has
no Toolkit, headers, books or cross prefix installed. `os2_environment` probes
them at startup of a request and reports `exists: false` for missing
directories; `os2_api_docs` marks each book `available: true|false`. Override
the defaults with `OS2MCP_HEADER_ROOTS`, `OS2MCP_BOOK_ROOT` and `OS2MCP_PREFIX`
when the OS/2 workspace lives elsewhere. Never claim a header or book was
consulted when the probe says it is missing.

## Attribution

The embedded reference in `os2ref/` comes from
[phaelonimaire/claude-os2-toolkit](https://github.com/phaelonimaire/claude-os2-toolkit)
(MIT, Copyright (c) 2026 phaelonimaire); the full licence is in
`os2ref/UPSTREAM-LICENSE.txt`. It contains no IBM headers or books. Facts about
the OS/2 interface are not owned by that project, and the corpus records how
each fact was established rather than asserting it without a source.

## Example request

```json
{"jsonrpc":"2.0","id":1,"method":"tools/call",
 "params":{"name":"os2_api_lookup","arguments":{"query":"DosOpen","limit":5}}}
```
