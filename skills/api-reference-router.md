# OS/2 API Reference Router

Routes tasks to the embedded `ref-*` API-reference docs (53 topics from the upstream claude-os2-toolkit corpus), with provenance tags and lookup discipline.

Use the `ref-*` skill IDs as the single source for OS/2 facts. Load the one or two
docs that match the task; never load the whole set, never invent a signature.

## Ground rules

1. **Never originate an ABI fact.** Prototype, constant, struct offset, ordinal,
   error code: if you cannot find it in a `ref-*` doc, it does not exist for you.
   Grep the doc, cite `ref-<doc>` (plus section/heading or line where useful) in
   your answer or code comment. Unsourced = say "unverified", do not fill in.
2. **An empty result is a fact about your probe, not the world.** A grep that
   returns nothing usually means wrong encoding (CP850-era text needs binary-safe
   search), wrong path, or wrong wording - match the docs' own terms (e.g. `INCL_*`
   macros, `PMERR_*`, `EAT_*`), not your paraphrase. Before concluding "not
   documented", prove the search works on a term you know is present.
3. **Provenance tags** (see the key below): every load-bearing fact in a `ref-*`
   doc carries one. Report it when you relay a fact, so the reader knows whether
   it is IBM's word, a binary observation, a measurement, or a derivation.

## Provenance tags

| Tag | Meaning | Trust for |
|---|---|---|
| `[DOC-IBM]` | IBM documentation: Toolkit/DDK headers, books, redbooks | meaning/semantics: units, constants, prototypes |
| `[OBS-RE]` | observed by reverse-engineering real OS/2 binaries or the kernel debugger | shape: offsets, sizes, call order, undocumented facts |
| `[OBS]` | measured on a running OS/2 system (capture kept) | behaviour, incl. where it contradicts the docs |
| `[DOC]` | other published references (osFree, EDM2), cross-checked | weaker than `[DOC-IBM]`; never launder into it |
| `[SRC]` | read from the source of a component running ON OS/2 (e.g. kLIBC) | that component's behaviour only, not OS/2's |
| `[INF]` | derived by reasoning over sourced facts | the most error-prone; re-argue, do not re-run |
| `[unverified]` | inline marker: author could not confirm it | an open task, not an answer |

Rules of thumb: `[OBS]` beats `[DOC-IBM]` for what a call *does* (programs were
tested against reality), but `[DOC-IBM]` still owns what the platform *is*. Where
they disagree, record the correction. `[SRC]` never overrides `[DOC-IBM]` on OS/2
itself. SMP/uniprocessor kernel variants sometimes differ (e.g. the local
InfoSeg is 36 bytes on UP, 44 on SMP) - the docs give both forms.

## Task -> ref-doc router

| If you are... | Load |
|---|---|
| Routing anywhere: the full doc list and provenance key | `ref-README` (start here if unsure) |
| Boot order / where a subsystem fits | `ref-boot-sequence` |
| Files, directories, find-first, file I/O | `ref-file-io` (large: filter by section) |
| Extended attributes (EAs) | `ref-extended-attributes` |
| Application memory: DosAllocMem, shared memory, suballocation | `ref-memory-api`; why arenas exist: `ref-memory-model` |
| ERROR_NOT_ENOUGH_MEMORY - arena limit or real RAM? | `ref-memory-model` ("Address space vs. committed storage") |
| Processes, threads, exit lists, priorities | `ref-process-thread` |
| Semaphores, pipes, queues, IPC | `ref-ipc-synchronization` (large: filter by section) |
| Exception handler chain, traps, XCPT_* | `ref-exceptions` |
| DLL loading, proc addresses, forwarders, `_DLL_InitTerm` | `ref-module-dll`; which DLL implements a Win*/Gpi* API: same doc |
| Calling conventions, .DEF files, ordinals, 16-bit far calls | `ref-calling-convention` |
| APIRET / ERROR_* / PMERR_* decoding | `ref-error-codes` |
| Timers, date/time | `ref-timers` |
| PM windows, message loop, WM_* handling, subclassing | `ref-pm-window-messaging` |
| Standard controls (WC_BUTTON, WC_CONTAINER, WC_NOTEBOOK...) | `ref-pm-controls`; controls PM does not ship: `ref-pm-controls-thirdparty` |
| Dialog templates, menus, accelerators, .RC resources, WinFileDlg | `ref-resources-and-dialogs` |
| GPI drawing, presentation spaces, transforms | `ref-gpi-drawing` |
| Fonts, text metrics, metafiles | `ref-gpi-fonts-and-metafiles` |
| Printing / spooler / DevOpenDC | `ref-printing-spooler` |
| Clipboard, DDE | `ref-clipboard-dde` |
| Drag and drop (DM_*, DRAGINFO) | `ref-drag-drop` |
| Text-mode console (Vio*/Kbd*/Mou*) | `ref-vio-kbd-mou` (large: filter by section) |
| Who owns the display from power-on to PM | `ref-video-stack` (large: filter by section) |
| Display-driver install (.DSC/.DSP, DSPINSTL) | `ref-display-driver-install` |
| INI profiles (Prf*, OS2.INI) | `ref-profiles-ini` |
| Code pages, Unicode, UniTranslateString | `ref-unicode-conversion` |
| Sockets (BSD-style) | `ref-tcpip-sockets`; the MPTS stack under it: `ref-tcpip-stack`; boot/config files/daemons: `ref-tcpip-services` |
| Porting POSIX code: fork/fd/signals/malloc under GCC/kLIBC | `ref-klibc-runtime-glue`; fork fails or is slow: section on `-Zfork` and forkable modules; SIGWINCH never fires, tty job control broken: its sections 4 and 9 |
| Device driver / IFS | `ref-drivers` + `ref-kernel-services` (DevHlp); how the kernel loads/calls drivers: `ref-driver-lifecycle` (large) |
| DASD device manager (DMD, IORBs) | `ref-dasd-device-manager` |
| Volume IOCtl, VPB/DPB | `ref-dasd-volume` |
| Hardware detection, Resource Manager, PREVIOUS.DAT | `ref-hardware-detection` |
| Error log (LOG.SYS, DosLogEntry) | `ref-error-log` |
| Security Enabling Services (logon, ISS) | `ref-security-enabling-services` |
| DOSCALL1.DLL data objects (who writes cell N) | `ref-doscall1-data-objects` (very large: filter by section) |
| 16<->32 thunking | `ref-thunking` |
| LX/NE executable format, fixups, import tables | `ref-executable-formats` |
| CONFIG.SYS, environment block | `ref-config-and-environment` |
| Sessions / screen groups | `ref-session-manager` (very large: filter by section) |
| InfoSeg / DosQuerySysInfo | `ref-infoseg` |
| PM message-queue kernel wake | `ref-message-queue` |
| PM graphics path (PMMERGE/GRADD) | `ref-pm-graphics` |
| WPS object classes (WPObject hierarchy), WPProgram objects | `ref-wps-classes` + `ref-som` |
| SOM runtime: classes, method resolution, IDL | `ref-som` |
| REXX: embedding (RexxStart), functions, subcommands, exits | `ref-rexx-api` |
| MCI / MMPM-2 multimedia | `ref-mmpm2-multimedia`; low-latency PCM: `ref-dart-audio`; video blitting: `ref-dive-video` |
| Device monitors, DosDebug | `ref-device-monitors-and-debug` |

## Large docs: use section filtering

Several docs exceed 50 KB (notably `ref-doscall1-data-objects`,
`ref-session-manager`, `ref-file-io`, `ref-ipc-synchronization`,
`ref-video-stack`, `ref-vio-kbd-mou`, `ref-driver-lifecycle`,
`ref-tcpip-stack`). When the MCP offers a section filter for a skill, pass the
topic keyword rather than pulling the whole doc; the table above plus each
doc's own headings are enough to pick the right one. Load the smallest slice
that answers the question, then widen only if it contradicts itself.

## Lookup workflow

1. Map the task to a row above; note 1-3 `ref-*` IDs.
2. Read the relevant sections; grep the embedded headers/structs by IBM's
   canonical names (`WinCreateStdWindow`, `FEA2`, `EAT_MVMT`, `RexxStart`).
3. Answer with the symbol, its meaning, and its provenance tag. If a fact is
   marked `[unverified]` or `[INF]`, relay that marker - do not promote it.
4. If the router has no row for the task, grep across the `ref-*` set first
   (search the symbol, not the concept); only then treat it as a gap.