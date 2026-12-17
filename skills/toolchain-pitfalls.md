# OS/2 cross-build pitfalls

These are the failures that repeatedly cost time in the EMX/OMF workspace.

## Environment

- Enter `/data/shell.nix` for **every** configure/build/install command:
  `nix-shell /data/shell.nix --run 'cmake --build <build-os2> --parallel 2'`.
  Hand-exported `OS2EMX_*` variables or a hand-prepended `PATH` miss details
  such as the OS/2 assembler ordering and will break incremental rebuilds with
  an assembler `execvp` error.
- Nix `NIX_CFLAGS_COMPILE_FOR_TARGET` may add `glibc-dev/include` as
  `-isystem`, breaking `#include_next` in C++ (`stdlib.h: No such file`). In
  host Nix builds, move only that glibc token to `-idirafter`; keep all other
  flags and never put host-workarounds into CMakeLists.txt.

## OMF/EMX specifics

- Objects and archives are OMF, not ELF. Use `emxomfar`, `emximp`, `emxbind`
  and the `i686-pc-os2-emx-*` binutils; standard GNU `ld`/`ar` output is not
  usable as an OS/2 binary.
- Static libraries must appear before their imports on the link line.
  `libcrypto.a` needs `pthreads_s.a` (an OMF import library for `pthr01.dll`).
- Imported DLL names appear in OMF modules without the `.dll` suffix
  (`libcn0`, `libcx0`, `Qt6Core`, `stdc++6`). Scanning binary strings for those
  names is a practical way to inventory runtime dependencies.
- Qt OS/2 import libraries are `.lib` files; the actual code lives in
  `Qt6*.dll`. Linking successfully does not ship those DLLs.

## CMake

- The OS/2 CMake port may abort in built-in `include_directories()`; the
  project overrides it with source-wide `-I` compiler flags. Keep that
  workaround in the source CMake, not in generated files.
- `Threads::Threads` is provided by the platform: define an empty imported
  interface target so `FindThreads` does not falsely detect `-lpthreads`.
- CMake developer warnings about policies (CMP0177/CMP0175) are not build
  errors; inspect the first real compiler or linker error instead.

## Verification

- `file` on a DLL/EXE only identifies the OS/2 binary format; it does not run
  the program. Transfer to OS/2 for runtime verification.
- A WPI must be checked with `file` (`OS/2 WarpIN Archive`) **and** by parsing
  its entries/CRCs back. The generator's own self-check is not sufficient
  evidence.
