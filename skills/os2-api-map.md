# OS/2 API families and how to look them up

The complete OS/2 Warp 4 Toolkit reference is available **offline** as INF/HTML
books in `/data/os2tk45/book` (`cp1-cp3.inf` Control Program, `pm1-pm5.inf`
Presentation Manager, `gpi1-gpi4.inf` GPI, `somref.inf` SOM, `xpg4ref.inf` C
library, `tcppr.inf` sockets, `mmref*.inf` multimedia). Use `os2_api_docs` to
find the right book and `os2_api_lookup` for the actual prototype: the tool
indexes declarations from `/data/os2tk45/h` (393 headers) and
`/data/os2emx/i686-pc-os2-emx/include`, so answers cite installed headers
rather than invented signatures. `/data/os2tk45/inc` holds 67 `.inc` files.

## Families and entry points

| Family | Prefix / header | Typical use |
|---|---|---|
| DOS low-level | `Dos*` (`bsedos.h`, `os2.h`) | files, memory, processes, threads, semaphores, queues, dates |
| Presentation Manager | `Win*` (`pmwin.h`) | windows, messages, dialogs, controls, WPS integration |
| Graphics Programming Interface | `Gpi*` (`pmgpi.h`) | presentation spaces, drawing, fonts, bitmaps, metafiles |
| Video and input | `Vio*`, `Kbd*`, `Mou*` (`os2.h`, `pmwin.h`) | text-mode video, keyboard and mouse |
| Device and async I/O | `Dev*`, `DosDevIOCtl`, `DosAsync*` | device drivers, serial/parallel ports |
| Subsystems | `Dos*SubSystem*`, `DosCreateThread` | OS/2 subsystem and threading model |
| NLS / country | `DosGetCountry`, `DosGetMessage` | locale, messages, code pages |
| REXX / dynamic linking | `Rexx*`, `DosLoadModule`, `DosQueryProcAddr` | REXX entry points, DLL loading |
| kLIBC / EMX | `libgen.h`, `unistd.h`, `pthread.h` | POSIX layer on OS/2, OMF import libs |
| LIBCx | `libcx/*.h` | socket and extension layer (`libcx0.dll`) |
| Qt OS/2 port | `qt6-base-os2` | QPA `qos2` platform plugin and OS/2 integration |

OS/2 headers use `INCL_*` macros (`INCL_DOS`, `INCL_WIN`, `INCL_GPI`, ...)
to decide which API families are exposed. Define the needed `INCL_*` macros
before including `os2.h`; `os2_api_lookup` searches all headers regardless of
those guards.

## Calling conventions

OS/2 32-bit APIs use `APIENTRY` (system calling convention) and `EXPENTRY`
for some PM callbacks; 16:16 pointers and handles (`HAB`, `HPS`, `HWND`) are
declared in the toolkit headers. When declaring an OS/2 API in C/C++, use the
exact typedefs and calling convention from the header rather than guessing.

Local extraction example:

```sh
grep -n 'APIENTRY[[:space:]]*DosOpen' /data/os2emx/i686-pc-os2-emx/include/os2.h
grep -rn 'WinRegisterClass\|GpiCreatePS' /data/os2tk45/h
```

## Official documentation

- OS/2 Toolkit 4.5 API reference (bitwiseworks mirror): `https://github.com/bitwiseworks/os2tk45`
- IBM OS/2 Toolkit documentation index: `https://www.edm2.com/index.php/IBM_OS/2_Toolkit_Documentation`
- OS/2 API reference online: `https://www.edm2.com/os2api/`
- Warp development manuals: `https://www.edm2.com/index.php/IBM_OS/2_Warp_Development_Manuals`
- Scanned Toolkit books: `https://archive.org/details/ToolkitDocs1`
- Scanned Warp 4 Toolkit documents: `https://archive.org/details/IBMOS2Warp4ToolkitDocuments2`
- kLIBC: `https://github.com/bitwiseworks/libc`
- LIBCx: `https://github.com/bitwiseworks/libcx`
- OS/2 PM programming notes: `https://os2notes.org/`
