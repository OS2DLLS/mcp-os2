# OS/2 system tray with Qt 6

## How the tray works on OS/2

OS/2 has no PM system-tray API. The notification area belongs to the XCenter
(XWorkplace / eComStation / ArcaOS desktop) widget named **Extended system
tray**, provided by `xsystray.dll`. Applications talk to that widget through a
**second** DLL also named `xsystray.dll`, the client API, found via `LIBPATH`.

The two same-named DLLs are the classic pitfall:

- The DLL inside the `xsystray-0_1_1.wpi` installer is the **widget plugin**
  (~6 KB, contains `XWPCenterExtendedSysTrayServer`). It has no `xst*`
  exports and must go into `<XWorkplace>\plugins\xcenter\`.
- The **API DLL** (~10 KB, exports all ten `xst*` functions) must be built from
  the source package (`apilib/xsystray.c`, `xsystray.def`) and placed next to
  the application EXE. Loading the widget DLL as the API produces
  `xsystray API incomplete` and no tray icon.

A fresh widget install only needs an XCenter restart; an upgrade needs a WPS
restart because the old DLL stays loaded. The widget broadcasts
`WM_XST_CREATED` when it starts, which is how clients re-add icons later.

## Working Qt 6 QPA implementation

The Qt 6 OS/2 platform plugin (`QOS2Integration`) has no built-in tray support.
The working implementation lives in
`/data/qt6-base-os2/src/plugins/platforms/os2/qos2systemtrayicon.{h,cpp}` and
is returned from `QOS2Theme::createPlatformSystemTrayIcon()`:

- Dynamically load the application-local API `xsystray.dll` with a static
  `QLibrary`; resolve `xstQuerySysTrayVersion`, `xstAddSysTrayIcon`,
  `xstReplaceSysTrayIcon`, `xstRemoveSysTrayIcon`, `xstSetSysTrayIconToolTip`,
  `xstQuerySysTrayIconRect`, `xstShowSysTrayIconBalloon`,
  `xstHideSysTrayIconBalloon`, `xstGetSysTrayCreatedMsgId`,
  `xstGetSysTrayMaxTextLen`.
- Do **not** register a custom window class: `WinRegisterClass()` and
  `WinQueryClassInfo()` can both fail on OS/2. Create an invisible top-level
  `WC_FRAME` window and hook it with `WinSubclassWindow()`. Keep the previous
  `PFNWP` per `HWND` and restore it in `cleanup()`. Store the instance in
  `QWL_USER`.
- Create that window **before** checking tray availability so a later
  `WM_XST_CREATED` broadcast can re-add icons.
- `QSystemTrayIconPrivate` calls `init()` before `updateIcon()`. Add a small
  placeholder pointer first, then let `updateIcon()` do the real add or
  `xstReplaceSysTrayIcon()`.
- Convert `QIcon` to `HPOINTER` with the exact Qt4 `toPmHBITMAP()` sequence:
  memory PS (`DevOpenDC`/`GpiCreatePS`/`GpiCreateLogColorTable`), 32-bpp color
  bitmap, 1-bpp AND/XOR mask, `GpiDrawBits(..., ROP_SRCAND)`, then
  `WinCreatePointerIndirect()` with `POINTERINFO.fPointer = FALSE`. A screen PS
  or a skipped `GpiDrawBits()` makes pointer creation fail with NULL.
- Map notifications: left click → `Trigger`, double click → `DoubleClick`,
  button 3 → `MiddleClick`; for context emit `contextMenuRequested()` and flip
  the PM Y coordinate with `QOS2Screen::Height() - (y + 1)`.
- Tooltips are capped by `xstGetSysTrayMaxTextLen()` (512 bytes incl. NUL).
  Balloons are not implemented in xsystray 0.1.1: report
  `supportsMessages() == false`.

Include `<QtCore/qt_os2.h>`, not bare `<os2.h>`; the plugin is built with
`QT_NO_CAST_FROM_ASCII`, so log messages need `QStringLiteral()`.

## Diagnostics on OS/2

Qt console warnings may be invisible in GUI apps. The plugin therefore writes
a file log only when `tray-debug.txt` exists in the application directory:

```cmd
COPY NUL tray-debug.txt
```

Start the app and read `tray-debug.log`. Expected successful lines:
`qos2 platform plugin loaded`, `createPlatformSystemTrayIcon called`,
`backend created`, `loaded <path>/xsystray.dll`, `tray window created <hwnd>`,
`xstAddIcon result 1 hwnd ...`.

Failure lines: `xsystray API incomplete` (wrong DLL), `widget not active`
(XCenter widget missing), `WinCreateWindow failed`, `DevOpenDC failed`,
`GpiCreateBitmap color/mask failed`, `WinCreatePointerIndirect failed`,
`xstAddIcon result 0`.

## Rebuild and package

```sh
nix-shell /data/shell.nix --run 'cmake -S /data/qt6-base-os2 -B /data/qt6-base-os2/build-os2 -DQT_HOST_PATH=/data/os2emx -DOS2EMX_PREFIX=/data/os2emx'
nix-shell /data/shell.nix --run 'make -C /data/qt6-base-os2/build-os2 QOS2IntegrationPlugin -j2'
cp /data/qt6-base-os2/build-os2/plugins/platforms/qos2.dll /data/os2emx/plugins/platforms/qos2.dll
# then rebuild the Vacuum wpi target; it copies qos2.dll and xsystray.dll from the prefix/repo
```

`QT_HOST_PATH=/data/os2emx` (host tools in `libexec`). A missing re-rooted
libb2 include path in the sysroot may need a symlink to the Nix store before
CMake can regenerate.

Sources: `https://trac.netlabs.org/qt4`, Odin32 changelog/Readme,
`https://trac.netlabs.org/xworkplace`, `https://doc.qt.io/qt-6/qsystemtrayicon.html`,
`https://svn.netlabs.org/repos/qt4/trunk/src/3rdparty/os2/xsystray/`.
