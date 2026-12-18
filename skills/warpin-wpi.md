# WarpIN / WPI packaging on Linux

`wic.exe` is an OS/2 host program; Wine cannot run OS/2 PM executables. On a
Linux cross-build host, generate the WPI directly from its documented format.
A native alternative built from WarpIN's own archive backend is
`/data/warpin/bin/wic` – see the skill `warpin-linux-tool`.

## Archive layout (WarpIN 0.9.13+, revision 3/4)

1. `WIArcHeader`, 0x214 bytes: magic bytes `77 04 02 BE`, revision, paths and
   names, `sPackages`, `usScriptOrig`, `usScriptCompr`, `lExtended`.
2. **Immediately after the header:** the bzip2-compressed WIS script. WarpIN
   reads it before the package headers. Include the trailing NUL in
   `usScriptOrig` and always compress the script, even if it grows.
3. One `WIPackHeader` (48 bytes) per package.
4. For each file: `WIFileHeader` (285 bytes, packed) followed by the payload.
   Payloads are bzip2 level 1; store raw when compression would enlarge them.
5. No trailer for plain (stub-less) archives.

WarpIN's CRC table uses polynomial **0xEBD88320**, not the standard CRC-32
polynomial. Initialize with `0xFFFFFFFF` and XOR with `0xFFFFFFFF` at the end.

## WIS install script

Plain text, HTML-like tags, UTF-8 with `CODEPAGE=1208`. Minimal shape:

```xml
<WARPIN CODEPAGE=1208>
<HEAD>
<PCK INDEX=1 PACKAGEID="Vendor\App\2\2\0"
     TARGET="$(WARPIN_DEFAULTAPPSPATH)\Vacuum" TITLE="App 2.2.0"
     SELECT NODESELECT
     CREATEOBJECT="WPProgram|App|<WP_DESKTOP>|EXENAME=$(1)\app.exe;OBJECTID=<APP_EXE>"
     >Package description.</PCK>
</HEAD>
<BODY>
<PAGE INDEX=1 TYPE=TEXT>
<NEXTBUTTON TARGET=0>~Install</NEXTBUTTON>
<TEXT>Installs App.</TEXT>
</PAGE>
</BODY>
</WARPIN>
```

`TARGET=0` on a `NEXTBUTTON` starts installation.

## Proven workflow

```sh
nix-shell /data/shell.nix --run 'cmake --build build-os2 --parallel 2'
nix-shell /data/shell.nix --run 'cmake --build build-os2 --target wpi'
```

The target stages a complete install tree (`cmake --install --prefix <stage>`),
packs it with a Python stdlib generator and verifies every entry by reading it
back. Validate independently with `file <out>.wpi` – it must report
`OS/2 WarpIN Archive`.

Rules: bundle all runtime DLLs and Qt plugins; do **not** include the plugin SDK
(headers/CMake files) in an end-user package; document only what the archive
really contains (translation catalogs only when `.qm` files were produced).

Sources: WarpIN SVN `https://svn.netlabs.org/repos/warpin/trunk/`,
`include/wiarchive/wiarchive.h`, `src/wiarchive/wiarchiverw.cpp`, and the
`file(1)` magic entry. Real WIS examples: Netlabs libc ticket 126
(`https://trac.netlabs.org/libc/ticket/126`) and AGEN's installer
(`https://fossies.org/linux/agena/installers/WarpIN/agena.wis`). ANPM/ RPM
metadata can be embedded in WIS HEAD as `<!-- RPM requires: ... -->`
(`https://www.arcanoae.com/wiki/anpm/warpin-packaging-tips-for-packagers-and-developers/`).
