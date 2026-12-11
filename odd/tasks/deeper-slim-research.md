# deeper-slim research (paused, not started)

Goal: get an AVD well below the current 4.73 GB host footprint. Reference:
simslim (iOS) goes 4.0 GB -> 0.9 GB. Status: analysis done, experiments pending.

## Log

- L1 (user, verbatim): "recien creamos el repo https://github.com/JuanPE44/avd-slim. usando medio de referencia este otro https://github.com/MobAI-App/simslim que bajo de 4gb a 0.9gb de uso. investiga y analiza nuestra implementacion para ver si podemos mejorar aun mas la optimizacion del emulador android para que sea mas liviano, 4gb todavia se me hace bastante, mira la estrategia que utilizaron de simslim"
- L2 (user): paused before experiments; resume when they are back. No experiment was run; the emulator was not restarted.

## Findings (measured on redmi13, emulator 36.6.11, API 34 google_apis arm64, M1 16 GB)

- simslim's only technique: persistent `launchctl disable` of ~175 simulator
  daemons (258 -> 70 processes). It works because simulator daemons are host
  processes. An AVD is a VM: the host sees guest RAM ever touched, and Linux
  fills free RAM with page cache, so debloat alone does not lower the host
  footprint.
- hw.ramSize=2048 in config.ini, but hardware-qemu.ini shows hw.ramSize=2560
  (guest MemTotal 2538144 kB): the emulator raised it. Reason unknown.
- phys_footprint 4830 MB ~= 2560 (guest RAM) + 1693 (dirty shared memory,
  34 regions of 128 MB, mostly compressed/swapped) + ~600 (MALLOC).
  Hypothesis, unconfirmed: guest RAM is charged twice. Supporting data point:
  4096 MB guest -> 8.01 GB, 2560 MB guest -> 4.73 GB (~2 MB host per guest MB;
  resolution and debloat also changed between those two).
- Launch flags (set by Gentle Shell, not by us): -no-audio -no-window
  -no-metrics -gpu auto -no-boot-anim. `-gpu auto` resolved to
  hw.gpu.mode=lavapipe in hardware-qemu.ini.
- Guest: 273 processes, MemAvailable 1.26 GB, Cached 986 MB, AnonPages 756 MB.
  Top RSS: system_server 348 MB, 4 GMS processes ~780 MB total, systemui 232,
  nexuslauncher 204, latin IME 194, messaging 180+141, contacts 152.
- Emulator flags that exist: -memory, -lowram, -prop name=value, -feature,
  -gpu, -no-snapshot, -no-snapstorage, -no-cache. Only google_apis android-34
  is installed locally.

## Experiments to run (each: cold boot, wait settle, `avd-slim measure`)

1. Why 2560: boot with -verbose, find the RAM bump message; try hw.ramSize
   1536 and `-memory 1536`; record guest MemTotal and host footprint.
2. `-lowram` (and/or -prop ro.config.low_ram=true) at each RAM size; check the
   user's Expo app (com.chabit.crm.development) still runs.
3. GPU modes: host vs swiftshader_indirect vs auto/lavapipe; compare MALLOC
   and total footprint.
4. Lighter image (needs user OK: ~1.5 GB download, separate test AVD):
   aosp_atd / google_atd / default (AOSP) for android-34. Trade-off: no
   Google sign-in, FCM push or Maps on AOSP.
5. Wider debloat list (messaging, contacts, more GMS-adjacent) only as a way
   to make a smaller guest RAM usable.

Open question for the product: launch flags (-lowram, -gpu, -memory) cannot be
set from config.ini, so avd-slim may need a `boot` command or a documented
flag set. Realistic target guess, unmeasured: 2-2.5 GB.

## Experiment results (cold boot, 90 s settle, no app open, `footprint` phys_footprint)

| Run | Flags | Real guest RAM | Host |
|---|---|---|---|
| base | -gpu auto, cfg 2048 | 2560 | 4747 MB |
| cfg-1536 | -gpu auto, cfg 1536 | 2560 | 4603 MB |
| flag-mem-1536 | -gpu auto -memory 1536 | 2560 | 4655 MB |
| lowram-2048 | -gpu auto -lowram | 2048 | 4101 MB |
| lowram-1536 | -gpu auto -memory 1536 -lowram, cfg 1536 | 1536 | 3301 MB |
| gpu-host | -gpu host | 2560 | 4512 MB |
| gpu-swiftshader | -gpu swiftshader_indirect | 2560 | 4669 MB |
| combo | -gpu host -memory 1536 -lowram, cfg 2048 | 1536 | 3210 MB |

- The emulator enforces a 2560 MB floor for this image ("Increasing RAM size to
  2560MB"), whatever config.ini or -memory say. So `tune --ram 2048` really
  yields 2560. `-lowram` removes the floor ("Removing any lower bound of RAM
  size"); ro.config.low_ram stays empty in the guest.
- With -lowram, `-memory 1536` alone is enough (config.ini stayed at 2048).
- ~1.6 MB of host footprint per MB of guest RAM (2048 -> 1536 saved 800 MB).
- -gpu auto resolves to lavapipe here; -gpu host saves ~235 MB at 2560 and
  ~90 MB at 1536.
- Combo at 1536: guest MemAvailable 444 MB idle. With the Expo dev launcher of
  com.chabit.crm.development open (am start; no Metro bundle loaded):
  avail 309 MB, swap used 792 MB, no lmkd kills, host 3159 MB.
  `monkey -p` did not launch the app; `am start -n` did.
- `gentle-device list` shows an emulator booted outside Gentle Shell as running.
- Not tested: 1280/1024 MB, a real Metro bundle under 1536, AOSP/ATD images.

## ATD image results (booted through `avd-slim boot --headless`, 90 s settle, no app open)

AVDs: `avdmanager create avd -d pixel_5`, then `avd-slim tune` (720x1600@320, 2 cores).

| Image (android-34, arm64) | Guest RAM | Guest MemAvailable | Processes | Host |
|---|---|---|---|---|
| google_apis (redmi13), plain emulator | 2560 | 1248 MB | 319 | 4747 MB |
| google_apis (redmi13) | 1536 | 444 MB | 311 | 3210 MB |
| aosp_atd | 1536 | 717 MB | 264 | 3100 MB |
| google_atd | 1536 | 725 MB | 279 | 3162 MB |
| aosp_atd | 1024 | 330 MB | 267 | 1813 MB |
| google_atd | 1024 | 339 MB | 288 | 2057 MB |

- At equal guest RAM the image barely changes the host footprint; it changes
  the headroom inside the guest, which is what allows 1024 MB.
- google_atd ships com.google.android.gms; aosp_atd does not.
- google_atd at 1024 MB with com.chabit.crm.development (355 MB APK pulled
  from redmi13, install-multiple, am start): Expo dev launcher on top, no lmkd
  kills, guest avail 222-229 MB, swap used 353 MB, host 2209-2330 MB.
- ATD images boot with debug.hwui.drawing_enabled=0: screencap is all black.
  After `adb shell setprop debug.hwui.drawing_enabled true` and restarting the
  app, the UI renders (screenshot checked). Not persistent across reboots;
  processes started before the setprop (launcher, SystemUI) were not checked.
- Each ATD image is ~8.1 GB on disk. The internal disk (8 GB free) could not
  hold the download ("No space left on device"), so both were installed with
  `sdkmanager --sdk_root=/Volumes/Kingston/Android/sdk-atd` and symlinked into
  ~/Library/Android/sdk/system-images/android-34/.
- Not tested: google_apis below 1536, a real Metro bundle on any of them,
  `-prop debug.hwui.drawing_enabled=true` at boot, ATD below 1024.

## Native review

- 64b5951 (boot): approved, lineage review-8574ab1e6724d394. Advisory findings
  on --port validation, signal exit message and RAM constants fixed in f0def18.
