# OS/2 runtime DLL inventory

A cross-linked application imports code from DLLs at runtime. Packaging only
the application EXE and plugin DLLs produces a program that fails to start on
a system without the build environment.

## Core runtime (kLIBC/GCC)

`libcn0.dll` (kLIBC), `libcx0.dll` (LIBCx), `gcc1.dll` (GCC runtime),
`stdc++6.dll` (C++ runtime, often the largest DLL), `ssp0.dll` (stack
protector), `pthr01.dll` (pthread runtime imported by `pthreads_s.a`).

## OpenSSL

`crypto3.dll`, `ssl3.dll`. Static `libcrypto.a` also needs the OMF pthread
import library at link time and `pthr01.dll` at runtime. `olm.dll` is needed
only when Matrix E2EE was built with libolm.

## Qt 6

`Qt6Core.dll`, `Qt6Gui.dll`, `Qt6Wgt.dll`, `Qt6Net.dll`, `Qt6Xml.dll`,
`Qt6Sql.dll`, `Qt6SP.dll` (SerialPort). Qt plugins are loaded dynamically:
`plugins/platforms/qos2.dll`, optional `qminimal.dll`/`qoffscr.dll`,
`plugins/imageformats/qgif.dll`, `qico.dll`, `qjpeg.dll`,
`plugins/sqldrivers/qsqlite.dll`, `plugins/tls/qopenssl.dll`, `qcert.dll`.
Also ship `qt.conf` when the application expects plugin paths relative to it.

## Fonts (emoji and Unicode symbols)

Qt's OS/2 QPA uses `QFreeTypeFontDatabase` and scans only `QT_QPA_FONTDIR`
or `C:/PSFONTS`. OS/2 system fonts have a serif UI face and no emoji glyphs,
so emoji/Unicode symbols render as empty boxes. Linux gets Noto Sans and
emoji fallback through fontconfig.

Two app-local mechanisms avoid system-wide font changes:

- Register bundled TTF files at startup with
  `QFontDatabase::addApplicationFont()` and keep their family names in
  `applicationFontFamilies()`; use the emoji family for emoji text and
  select a sans-serif family (e.g. `QApplication::setFont(QFont("Noto Sans"))`)
  on OS/2 when a nicer UI font is wanted.
- A standalone WarpIN package installs the fonts into `C:\PSFONTS` for all
  Qt applications:
  `https://github.com/OS2DLLS/os2-emoji-font-package.git`

That package installs `NotoSans-Regular.ttf`, `NotoSans-Bold.ttf` and
`NotoColorEmoji.ttf`. Noto Color Emoji is OFL-1.1 (ship the license) and uses
CBDT color glyphs; on a Qt build without color-font support use a monochrome
emoji font instead.

## How to discover the exact set

OMF modules record imported module names without the `.dll` extension. Scan
all built EXEs/DLLs for the basenames of DLLs in the sysroot and prefix:

```sh
for f in $(find <build-os2> -name '*.dll' -o -name '*.exe'); do
  strings -a "$f" | grep -E '^(libcn0|libcx0|gcc1|stdc\+\+6|ssp0|pthr01|Qt6[A-Za-z]+|crypto3|ssl3|olm)$'
done | sort -u
```

Include Qt plugins explicitly even if no binary imports them directly – Qt
loads them by name through QPA.

## What not to ship

Do not include the plugin SDK (headers and CMake files for building external
plugins) in an end-user WarpIN archive. Include translation catalogs only if
the build actually produced `.qm` files; `cmake --install` marks them optional.
