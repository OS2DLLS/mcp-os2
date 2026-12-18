# Native Linux WarpIN tool (wic)

`wic.exe` is an OS/2 PM program and cannot run under Linux/Wine. A native Linux
packer built from WarpIN's own `WIArchiveRW` backend is installed at
`/data/warpin/bin/wic` (source: `/data/warpin/linux`, checkout: `/data/warpin`).

## Build or refresh

```sh
cd /data/warpin/linux
make clean && make && make install
```

The build uses a small compatibility layer for `cppbase` and the OS/2 C runtime,
plus fixed 32-bit field types in `wiarchive.h` so the on-disk structures match
WarpIN's 32-bit format. Only a C++ compiler and system bzip2 headers are needed.

## Pack

Stage a complete install tree (application, plugins, Qt DLLs and plugins,
OpenSSL, pthreads, kLIBC/GCC runtime; no SDK), then:

```sh
/data/warpin/bin/wic OUTPUT.wpi \
  -c STAGING_DIR -s SCRIPT.wis \
  -n "Vacuum" -x sdk [-a 1] [-q] [mask ...]
```

The output file must not exist – WarpIN validates existing archives on open and
rejects ones written by an incompatible earlier build.

## Verify

- `file OUTPUT.wpi` must say `OS/2 WarpIN Archive`.
- Parse the archive back: compressed WIS script immediately after the 532-byte
  header, then the package header, then `WIFileHeader` + payload per entry.
  Decompress method-1 entries and compare to the staging files byte-for-byte.

Keep the WIS script ASCII and omit `CODEPAGE` (WarpIN then defaults to codepage
850). Using `CODEPAGE=1208` needs WarpIN 1.0.19+ with matching xwphelpers; older
builds abort with `pCodec is NULL.`. Upstream reports show the same message when
`warpin.exe` is newer than `wpirtl.dll` in `LIBPATH`, so check the OS/2 runtime
DLLs before editing the package.

WarpIN does not check entry CRCs on extraction; upstream `wic.exe` writes
inconsistent CRC values for stored files. The Linux port fixes CRC finalisation,
but byte-level round-trip comparison is the reliable acceptance test.

See `/data/warpin/README.md` and `/data/warpin/linux/README.md` for details.
