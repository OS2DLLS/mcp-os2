# OS/2 cross-compilation environment from OS2DLLS

`https://github.com/OS2DLLS` is a GitHub **organization** mirroring the `/data`
workspace (there is no repository named `OS2DLLS`). `nix.git` (branch `master`)
contains the Nix host shell (`shell.nix`), `Makefile` and `README.md`; the other
repositories contain the cross toolchain, target libraries and Qt ports. Nix
supplies **Linux host tools only**; the EMX target compiler and sysroot are
built separately and installed under `/data/os2emx`.

## Repositories

```sh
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
git clone https://github.com/bitwiseworks/os2tk45.git /data/os2tk45
```

Use fresh build trees below `/data/build-nix`; never `/data/build`.

## Enter the shell and bootstrap

Always run configure/build/install inside the shell. Do not hand-export
`OS2EMX_*` variables; the shell sets the sysroot, compilers, OMF archiver and
the PATH order that makes the OS/2 assembler reachable.

```sh
nix-shell /data/nix/shell.nix --run 'make -C /data/nix all'
```

`make all` runs, in order: `preflight`, `cross-os2emx`, `libc-os2`, `libcx`,
`libb2-os2`, `openssl`, `qt-host`, `qt-base`, `qt-serialport`, `libolm`. The
bootstrap stages normalize host vs target flags (`HOST_ENV` unsets target
compiler variables), so a native Linux GCC builds the cross tools and Linux Qt
host tools. The checked-in `nix.git` shell may set `CMAKE_MAKE_PROGRAM` to the
host CMake; the working `/data/shell.nix` uses `ninja` – verify the variable
after cloning before configuring any project.

Verify before building applications:

```sh
nix-shell /data/nix/shell.nix --run '
  printf "target=%s prefix=%s sysroot=%s\n" "$OS2EMX_TARGET" "$OS2EMX_PREFIX" "$OS2EMX_SYSROOT"
  test -x "$OS2EMX_CC" && test -x "$OS2EMX_CXX" && test -x "$OS2EMX_AR"
  test -f "$OS2EMX_SYSROOT/include/stdlib.h"
  test -x "$OS2EMX_PREFIX/bin/emximp"
'
```

An OMF object or a successful link only proves target compilation; it does not
prove the binary was run on OS/2.

## Important paths

| Variable | Value | Purpose |
|---|---|---|
| `OS2EMX_TARGET` | `i686-pc-os2-emx` | GCC target triplet |
| `OS2EMX_PREFIX` | `/data/os2emx` | installed target prefix |
| `OS2EMX_SYSROOT` | `/data/os2emx/i686-pc-os2-emx` | target headers/libs |
| `OS2EMX_BUILD_ROOT` | `/data/build-nix` | all build artifacts |
| `OS2EMX_CMAKE_TOOLCHAIN_FILE` | `/data/cross-os2emx/cmake/os2emx-default.cmake` | CMake toolchain |
