# Input lag

Running this repo's Age of Empires: The Rise of Rome 1.0
(`empires.exe` and `EMPIRESX.EXE`)
has input lag, discovered in 2026-12, the reason is still unknown:

* **Clicks are sometimes delayed or lost**, very likely when the mouse is moving.
* **Hotkey sequences are sometimes lost**: pressing B then E to build a House
  sometimes works, sometimes only B is received.
  This still happens even with zero mouse movement.

Tried, the lag stays the same:

* **OS & Hardware:**
  * Windows 11 vs the latest Windows 10,
    also on an old machine where the game ran fine for years.
  * Wired USB mouse tested at `500 Hz` vs `125 Hz` polling rate:
    same feeling, clicks are still lost while the mouse is moving.
  * Note: "Enhance pointer precision" kept at default (on),
    as it has always been enabled on all past setups where the game worked fine.
* **CPU & Engine Simulation Speed:**
  * Single-core CPU affinity (`CPU 0` only via Task Manager): lag unchanged.
  * In-game simulation speed (`2.0` Fast vs `1.0` Slow): lag unchanged.
  * Zero mouse movement (hands off mouse while pressing `B` then `E`):
    `E` is still occasionally dropped, ruling out `WM_MOUSEMOVE` queue flooding.
* **Single Player vs. Multiplayer:**
  * Reproduces in offline Single Player (Random Map).
  * In Multiplayer, `B` then `E` hotkey drops get worse
    (expected due to multiplayer command-turn latency),
    while the dropped mouse clicks while moving remain the same.
* **Display & Resolution:**
  * Mostly an external `3840x2160` screen at `200%` scale (set as primary),
    a few tries on the laptop screen `2560x1600` at `150%` scale.
  * Single native screen: old laptop's built-in `1920x1080` screen at `100%` scale, `60 Hz`,
    external screen unplugged.
    Lost `E` in `B` then `E` became much rarer,
    but clicks are still lost while the mouse is moving.
  * Lowered in-game resolution to `1366x768` (from `1920x1080`): lag unchanged.
* **DirectDraw Wrappers:**
  * With vs without `cnc-ddraw` (without it, the game also runs slower).
  * Replaced `cnc-ddraw` with `DDrawCompat v0.7.2`: lag unchanged.
  * Older game copy [aoe_ror_hd](https://github.com/daominah/aoe_ror_hd)
    (archived, uses `wndmode.dll` with `UseDirectInput=1`, `UseCursorSet=1`,
    `UseCursorGet=1`, `UseCursorMsg=0`, `CommandLine=nostartup systemmemory mfill`),
    played without problems for years by me and friends on many computers:
    on the same old laptop setup, clicks are also lost while the mouse is moving.
    So the mouse problem is not caused by this repo's files or `cnc-ddraw`.
* **DirectInput & `ddraw.ini` Overrides:**
  * Placed `dinputto8` (`dinput.dll`) next to `empires.exe`
    so DirectInput calls went through DirectInput 8
    instead of Windows' older DirectInput code: lag unchanged.
  * Edited `[ddraw]` (`renderer=gdi`)
    and `[empires]` / `[empiresx]` (`no_dinput_hook=false`, `adjmouse=false`,
    `renderer=gdi`, `maxfps=60`) in `ddraw.ini`:
    lag unchanged (and `adjmouse=false` made the mouse pointer move erratically).
* **Compatibility, Audio & Locale:**
  * Windows 7 compatibility mode (breaks the picture with `cnc-ddraw`, lag unchanged).
  * Windows compatibility settings "Disable fullscreen optimizations"
    and "High DPI scaling override: Application":
    Windows already turns them on and locks them for this game.
  * Sound off, by running `empires.exe NOSOUND`: lag unchanged.
  * Keyboard input method: none active, US English layout only.
* **Background Apps & Services:**
  * Checked running apps by name against known hook/overlay culprits
    (PowerToys, AutoHotkey, Xbox Game Bar, Discord, NVIDIA overlays,
    Logitech or Razer tools): none of them running,
    only Steam and the TeamViewer service matched.
    A name check is less thorough than Safe Mode, which did not show up to boot into.
  * Stopped TeamViewer service and restarted PC (Steam also closed): lag unchanged.
* **Hardware Sanity Check:**
  * Same machine, same inputs in Age of Empires II: Definitive Edition (fullscreen),
    started while `empires.exe` was still running:
    building a House with `B` then `E` and right clicking around the Town Center
    work without a problem.
    So the mouse and the keyboard are fine,
    the problem is in how this old game receives its inputs.

Main suspect, with low certainty:
a recent Windows update changed how Windows passes inputs to old games,
on both Windows 10 and Windows 11.

## Next things to try

* **Test in Wine (Linux Live USB):** Run the exact same game folder under Wine
  on the same hardware to confirm whether the issue comes from Windows' current input stack.
* **Test UPatch HD (`1.2-R4`):** Install UPatch HD on a separate copy of the game folder
  (removing `cnc-ddraw` first) and test whether its binary-level engine
  and mouse input fixes ("Fast right-click mouse control")
  resolve the dropped clicks and `B` → `E` hotkeys.
  (Note: UPatch HD uses *Definitive Edition* balance by default,
  though classic `Balance v1.0` can be toggled in its launcher.)
* **Check recent Windows Quality Updates (`KB` numbers):**
  Compare Windows Update history across the Windows 10 and Windows 11 machines
  for a shared late-2026 cumulative update and test uninstalling it.
