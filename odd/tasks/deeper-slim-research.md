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
