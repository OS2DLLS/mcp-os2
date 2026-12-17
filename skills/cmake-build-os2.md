# Cross-building Qt applications for OS/2

Use `nix-shell /data/shell.nix --run '...'` for every configure, build and
install command. The shell sets `CMAKE_GENERATOR=Ninja` and
`CMAKE_BUILD_PARALLEL_LEVEL=2`; use a build directory outside the source tree,
for example `~/Projekte/os2/vacuum-os2/build-os2`.

## Configure

Point CMake at the installed OS/2 Qt packages and the Linux Qt host tools:

```sh
nix-shell /data/shell.nix --run 'cmake -S <source> -B <build-os2> \
  -DCMAKE_TOOLCHAIN_FILE=/data/cross-os2emx/cmake/os2emx-default.cmake \
  -DOS2EMX_PREFIX=/data/os2emx \
  -DCMAKE_PREFIX_PATH=/data/os2emx \
  -DQt6_DIR=/data/os2emx/lib/cmake/Qt6 \
  -DQT_HOST_PATH=/data/os2emx \
  -DBUILD_TESTING=ON -DCMAKE_BUILD_TYPE=Release'
nix-shell /data/shell.nix --run 'cmake --build <build-os2> --parallel 2'
```

`moc`, `rcc` and `uic` must be Linux host binaries; target Qt libraries must
never be used as host tools. Keep target prefix, host prefix and build tree
separate and use a new build directory after toolchain changes.

## Link rules learned the hard way

- kLIBC provides `Threads::Threads` on OS/2. Define it as an empty imported
  interface target instead of letting `FindThreads` detect a nonexistent
  `-lpthreads`; its static try-compile otherwise produces false positives.
- Static OpenSSL (`libcrypto.a`) references `_pthread_*`. Attach the OMF import
  library once to the imported target after `find_package(OpenSSL)`:

  ```cmake
  get_filename_component(dir "${OPENSSL_CRYPTO_LIBRARY}" DIRECTORY)
  set_property(TARGET OpenSSL::Crypto APPEND PROPERTY
    INTERFACE_LINK_LIBRARIES "${dir}/pthreads_s.a")
  ```

  Do not add it per plugin: the imported-target fix preserves the required
  archive-before-import link order for every current and future consumer.
- Never edit `build.ninja` or `CMakeFiles/`; CMake regeneration overwrites
  them. Fix the source CMake that defines the target.
- If a rebuild fails with an assembler `execvp` error, the OS/2 tools are
  missing from `PATH` – rerun inside `/data/shell.nix`, do not tweak flags.

## Runtime dependencies of the installed application

The cross link uses import libraries, so installed Qt DLLs and the kLIBC/GCC
runtime must be shipped with the application: `Qt6Core/Gui/Wgt/Net/Xml/Sql/SP`,
`crypto3`, `ssl3`, `pthr01`, `gcc1`, `stdc++6`, `ssp0`, `libcn0`, `libcx0`,
optionally `olm`, plus Qt plugins (`platforms`, `imageformats`, `sqldrivers`,
`tls`). Without them an installed binary needs the build toolchain.
