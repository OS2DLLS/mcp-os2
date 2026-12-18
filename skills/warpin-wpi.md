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

WIS is plain text with HTML-like tags. Keep scripts ASCII and omit `CODEPAGE`:
WarpIN then uses codepage 850, which avoids the UTF-8 codec path. `CODEPAGE=1208`
requires WarpIN 1.0.19+ **and** a matching xwphelpers build; with older versions
installation aborts with `pCodec is NULL.`. Verified upstream cause of that
message: a new `warpin.exe` combined with an old `wpirtl.dll` in `LIBPATH`
(`https://groups.google.com/g/comp.os.os2.apps/c/xcTIzRzMUE8`). Check the DLL
version/path on OS/2 before changing the script. Minimal shape:

```xml
<WARPIN>
<HEAD>
<PCK INDEX=1 PACKAGEID="Vendor\App\2\2\0"
     TARGET="$(WARPIN_DEFAULTAPPSPATH)\Vacuum" TITLE="App 2.2.0"
     SELECT NODESELECT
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

`TARGET=0` on a `NEXTBUTTON` starts installation. Add `CREATEOBJECT` only after
this baseline works; WPS-object creation uses extra codepage conversions and can
surface as `pCodec is NULL.` on older WarpIN builds. Keep IDs free of spaces.
A proven robust shape uses quoted attributes and four pages (TEXT, CONTAINER,
CONFIGURE, TEXT with `TARGET="0"`); put the product description on the CONTAINER
page, where users can also change the target path.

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

## Standalone asset/font packages

Not every installable asset has to be inside the application WPI. A font
package is a useful separate WPI: it installs fonts into a shared OS/2
directory for all Qt applications instead of duplicating them in every app.
Public example: `https://github.com/OS2DLLS/os2-emoji-font-package.git`
(`./build.sh` produces `vacuum-emoji-fonts-1.0.0-os2.wpi` with Noto Sans
Regular/Bold, Noto Color Emoji and the license notice, installed into
`C:\PSFONTS`). Keep its WIS ASCII/CRLF, omit `CODEPAGE`, and validate the
result with `file ...wpi` (`OS/2 WarpIN Archive`). Remember that installing a
font does not change an application's default Qt font: the app must select
the family explicitly.

Sources: WarpIN SVN `https://svn.netlabs.org/repos/warpin/trunk/`,
`include/wiarchive/wiarchive.h`, `src/wiarchive/wiarchiverw.cpp`, and the
`file(1)` magic entry. Real WIS examples: Netlabs libc ticket 126
(`https://trac.netlabs.org/libc/ticket/126`) and AGEN's installer
(`https://fossies.org/linux/agena/installers/WarpIN/agena.wis`). ANPM/ RPM
metadata can be embedded in WIS HEAD as `<!-- RPM requires: ... -->`
(`https://www.arcanoae.com/wiki/anpm/warpin-packaging-tips-for-packagers-and-developers/`).
