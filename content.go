package main

import (
	"fmt"
	"strings"
)

func crossBuildPlan(stage string) string {
	sections := map[string]string{
		"clone": `# 1. Get the sources (OS2DLLS is a GitHub organization mirroring /data)
git clone https://github.com/OS2DLLS/nix.git /data/nix
git clone https://github.com/OS2DLLS/cross-os2emx.git /data/cross-os2emx
git clone https://github.com/OS2DLLS/binutils-os2.git /data/binutils-os2
git clone https://github.com/OS2DLLS/gcc-os2.git /data/gcc-os2
git clone https://github.com/OS2DLLS/cmake-os2.git /data/cmake-os2
git clone https://github.com/OS2DLLS/libc-os2.git /data/libc-os2
git clone https://github.com/OS2DLLS/libcx-os2.git /data/libcx
git clone https://github.com/OS2DLLS/libb2-os2.git /data/libb2
git clone https://github.com/OS2DLLS/openssl-os2.git /data/openssl-os2
git clone -b main https://github.com/OS2DLLS/qt6-base-os2.git /data/qt6-base-os2
git clone https://github.com/OS2DLLS/qt6-serialport-os2.git /data/qt6-serialport-os2
git clone https://github.com/OS2DLLS/libolm.git /data/libolm
git clone https://github.com/bitwiseworks/os2tk45.git /data/os2tk45`,
		"shell": `# 2. Enter the Nix host shell - never hand-export OS2EMX_* variables
nix-shell /data/nix/shell.nix

# Verify what the shell actually configured:
printf 'target=%s prefix=%s sysroot=%s build=%s\n' \
  "$OS2EMX_TARGET" "$OS2EMX_PREFIX" "$OS2EMX_SYSROOT" "$OS2EMX_BUILD_ROOT"
test -x "$OS2EMX_CC" && test -x "$OS2EMX_CXX" && test -x "$OS2EMX_AR"
test -f "$OS2EMX_SYSROOT/include/stdlib.h"`,
		"bootstrap": `# 3. Bootstrap the target toolchain and target libraries
# Run from inside /data/shell.nix; build outputs go to /data/build-nix.
nix-shell /data/shell.nix --run 'make -C /data/nix all'

# Stage order (see /data/nix/Makefile):
#   preflight -> cross-os2emx -> libc-os2 -> libcx -> libb2-os2
#   -> openssl -> qt-host -> qt-base -> qt-serialport -> libolm
# Host-only stages clear target compiler flags via HOST_ENV.
# After cloning nix.git verify CMAKE_MAKE_PROGRAM (ninja vs host cmake).`,
		"app": `# 4. Cross-build an application (example: Vacuum)
nix-shell /data/shell.nix --run 'cmake -S ~/Projekte/os2/vacuum-os2 -B ~/Projekte/os2/vacuum-os2/build-os2 \
  -DCMAKE_TOOLCHAIN_FILE=/data/cross-os2emx/cmake/os2emx-default.cmake \
  -DOS2EMX_PREFIX=/data/os2emx -DCMAKE_PREFIX_PATH=/data/os2emx \
  -DQt6_DIR=/data/os2emx/lib/cmake/Qt6 -DQT_HOST_PATH=/data/os2emx \
  -DBUILD_TESTING=ON -DCMAKE_BUILD_TYPE=Release'
nix-shell /data/shell.nix --run 'cmake --build ~/Projekte/os2/vacuum-os2/build-os2 --parallel 2'`,
		"verify": `# 5. Verify and package
file <build-os2>/vacuum.exe                 # must be an OS/2 executable
nix-shell /data/shell.nix --run 'cmake --build <build-os2> --target wpi'
file <build-os2>/packages/*.wpi             # must say "OS/2 WarpIN Archive"
# Running the binary still requires a real OS/2 system.`,
	}
	order := []string{"clone", "shell", "bootstrap", "app", "verify"}
	if stage == "" || stage == "all" {
		parts := []string{}
		for _, key := range order {
			parts = append(parts, sections[key])
		}
		return strings.Join(parts, "\n\n")
	}
	if section, ok := sections[stage]; ok {
		return section
	}
	return fmt.Sprintf("unknown stage %q (use clone, shell, bootstrap, app, verify or all)", stage)
}

func warpinGuide(topic string) string {
	sections := map[string]string{
		"format": `WPI layout: WIArcHeader (0x214 bytes, magic 77 04 02 BE), then the
bzip2-compressed WIS script, then one 48-byte WIPackHeader per package, then
for each file a 285-byte packed WIFileHeader followed by its payload. Payloads
are bzip2 level 1 unless compression would enlarge them. WarpIN's CRC uses
polynomial 0xEBD88320 - not the standard CRC-32 polynomial.`,
		"wis": `WIS is plain text (HTML-like tags, UTF-8, CODEPAGE=1208). A package needs
<PCK INDEX=... PACKAGEID="Vendor\App\maj\min\patch" TARGET="$(WARPIN_DEFAULTAPPSPATH)\App"
TITLE="..." SELECT NODESELECT>. A <PAGE INDEX=1 TYPE=TEXT> with
<NEXTBUTTON TARGET=0> starts installation. Include the trailing NUL in
usScriptOrig and always compress the script.`,
		"dependencies": `Ship the full runtime: Qt6Core/Gui/Wgt/Net/Xml/Sql/SP DLLs and Qt plugins
(platforms, imageformats, sqldrivers, tls), crypto3/ssl3/pthr01, gcc1,
stdc++6, ssp0, libcn0, libcx0, optional olm.dll. The cross link uses import
libraries, so a successful link does not ship these DLLs.`,
		"verify": `Verify twice: run "file package.wpi" (must report "OS/2 WarpIN Archive")
and parse every entry back, checking sizes and WarpIN CRCs. A generator's own
self-check is not independent evidence.`,
		"exclude-sdk": `Do not ship the plugin SDK (headers and CMake files) in an end-user WPI.
Exclude the top-level sdk directory when building the archive. Translation
catalogs belong in the archive only when the build actually produced .qm files.`,
	}
	if topic == "" || topic == "all" {
		skill, ok := skillByIDGlobal("warpin-wpi")
		if ok {
			return skill
		}
		parts := []string{}
		for _, key := range []string{"format", "wis", "dependencies", "verify", "exclude-sdk"} {
			parts = append(parts, sections[key])
		}
		return strings.Join(parts, "\n\n")
	}
	if section, ok := sections[topic]; ok {
		return section
	}
	return fmt.Sprintf("unknown topic %q (use format, wis, dependencies, verify, exclude-sdk or all)", topic)
}

func skillByIDGlobal(id string) (string, bool) {
	skill, ok := newServer().skillByID(id)
	if !ok {
		return "", false
	}
	return skill.Content, true
}

func (s *server) prompts() []map[string]any {
	return []map[string]any{
		{
			"name":        "os2-cross-build",
			"description": "Bootstrap and use the OS/2 cross-compilation workspace from OS2DLLS",
			"arguments": []map[string]any{
				{"name": "stage", "description": "clone, shell, bootstrap, app or verify", "required": false},
			},
		},
		{
			"name":        "os2-warpin-package",
			"description": "Build a self-contained WarpIN installer for an OS/2 application",
			"arguments":   []map[string]any{},
		},
		{
			"name":        "os2-api-research",
			"description": "Find an OS/2 API declaration and explain its calling convention",
			"arguments": []map[string]any{
				{"name": "query", "description": "function name or API family", "required": true},
			},
		},
		{
			"name":        "os2-environment-check",
			"description": "Probe which OS/2 headers, Toolkit books and target prefix exist on this host before answering",
			"arguments":   []map[string]any{},
		},
		{
			"name":        "os2-api-reference",
			"description": "Answer an OS/2 API question from the embedded, source-tagged reference without fetching external repositories",
			"arguments": []map[string]any{
				{"name": "topic", "description": "API area or function, e.g. DosOpen, WM_ messages, extended attributes", "required": true},
			},
		},
	}
}

func (s *server) prompt(name string) (string, error) {
	switch name {
	case "os2-cross-build":
		return "Use the os2_skill_get skill 'cross-compile-setup' and the os2_cross_build_plan tool. " +
			"Run every configure/build command inside /data/shell.nix. Build outputs belong under /data/build-nix. " +
			"Verify the toolchain before building applications and never hand-export OS2EMX_* variables.", nil
	case "os2-warpin-package":
		return "Use the skill 'warpin-wpi' and the warpin_guide tool. Stage a complete install tree " +
			"(Qt DLLs and plugins, OpenSSL, pthreads, kLIBC/GCC runtime). Do not use wic.exe on Linux; " +
			"generate the WPI directly. Exclude the SDK and verify with file plus a full entry/CRC read-back.", nil
	case "os2-api-research":
		return "Use os2_api_lookup for the real declaration in the installed OS/2 Toolkit or kLIBC headers, " +
			"os2_api_docs to find the matching offline INF reference book, and the skill 'os2-api-map' " +
			"for the API family and calling convention. Never invent a signature; cite the header file " +
			"and line returned by the lookup. If os2_environment reports no headers or books, say so " +
			"instead of claiming a local source was consulted.", nil
	case "os2-environment-check":
		return "Call os2_environment first. Only claim headers, Toolkit books or a target prefix are " +
			"available when its probe reports exists: true. Set OS2MCP_HEADER_ROOTS, OS2MCP_BOOK_ROOT " +
			"and OS2MCP_PREFIX when the OS/2 workspace lives outside the default /data paths.", nil
	case "os2-api-reference":
		return "The verified OS/2 API reference is embedded: search it with os2_search (scope 'reference') " +
			"or read the router skill 'api-reference-router' and the relevant 'ref-*' skill. Use " +
			"os2_skill_get with the 'section' argument for large docs instead of pulling a whole " +
			"reference file. Keep each fact's provenance tag ([DOC-IBM], [OBS-RE], [OBS], [INF], [SRC]) " +
			"and cite the doc ID. Never invent a signature; if the embedded corpus does not answer it, " +
			"say so rather than fetching an external repository.", nil
	default:
		return "", fmt.Errorf("unknown prompt %q", name)
	}
}

func environmentResource() string {
	probe := asJSON(environment())
	return "# OS/2 MCP environment\n\n" +
		"## Repositories\n\n" +
		"- Organization mirror: https://github.com/OS2DLLS\n" +
		"- Nix host shell: https://github.com/OS2DLLS/nix.git\n" +
		"- Cross toolchain: https://github.com/OS2DLLS/cross-os2emx.git\n" +
		"- Toolkit headers: https://github.com/bitwiseworks/os2tk45.git\n\n" +
		"## Probed local paths\n\n" +
		"These paths are checked at runtime; `exists: false` means the data is not " +
		"installed on this host. Defaults can be replaced with `OS2MCP_HEADER_ROOTS`, " +
		"`OS2MCP_BOOK_ROOT` and `OS2MCP_PREFIX`.\n\n```json\n" + probe + "\n```\n\n" +
		"## Rules\n\n" +
		"Run every configure, build and install command inside `/data/shell.nix` when that shell exists.\n" +
		"Host tools must be Linux binaries; target binaries must be OS/2 OMF.\n" +
		"A successful link proves compilation, not runtime correctness on OS/2.\n" +
		"Never claim a header or book was consulted when the probe reports it missing.\n"
}
