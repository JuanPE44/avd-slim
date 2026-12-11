# avd-slim

CLI that cuts the host memory an Android emulator (AVD) uses: a lighter hardware profile,
a reversible debloat of background Google apps, and a before/after measurement.

## Specs

- S1. Purpose: "crear un repo para que otras personas puedan optimizar su emulador android". Reference: https://github.com/MobAI-App/simslim (iOS-only equivalent).
- S2. Language: "la que veas conveniente" → Go, standard library only.
- S3. Host OS: "nose que tan costoso es agregar mas sistemas operativos, si es facil agrega mas si es complicado agrega solo macos" → macOS, Linux, Windows.
- S4. Publishing: "subilo y crea el repo en la cuenta de JuanPE44"; name: "avd-slim".
- S5. Scope (proposal the user accepted): (1) hardware profile of the AVD (RAM, resolution, cores, boot mode) with automatic backup; (2) system debloat from a reviewed package list grouped by category, with `--except` and an `off` that restores everything; (3) measurement of the emulator footprint before/after.

## Tasks

- T1 [S1,S2,S5.1] AVD config: list, tune (backup + skin.name), restore — inline — commit: e4ce35e
- T2 [S5.2] debloat categories, `debloat` / `rebloat` via adb — inline — commit: b6ecd24
- T3 [S3,S5.3] measure emulator process memory on macOS/Linux/Windows — inline — commit: 71a54b3
- T4 [S1,S3] README, LICENSE, CI (go test on 3 OSes) and release builds — inline — commit: 59a62bc
- T5 [S4] create github.com/JuanPE44/avd-slim and push — inline — commit: n/a (pushed 36df374; CI green on macOS/Linux/Windows)

## Log

- L1. User: "lo corri yo aproposito pero consume una banda, https://github.com/MobAI-App/simslim este recurso nos peude ayudar a que consuma menos recursos" / "si la uso a la vm. cerra el emulador y hace la mejora. ademas de eso estaria interesante ver la opcion de crear un repo para que otras personas puedan optimizar su emulador android"
- L2. Evidence (manual run on redmi13, Android 14 google_apis arm64, 16 GB M1 host): phys_footprint 8.01 GB → 4.72 GB after ramSize 4096→2048, 1080x2400@440→720x1600@320, 4→2 cores, cold boot, 18 packages disabled. `skin.name` overrides hw.lcd.* and must change too.
- L3. Decisions by user: language "la que veas conveniente"; OS "si es facil agrega mas"; location "Local + GitHub en tu cuenta" (JuanPE44); name "avd-slim".
- L4. Native review of e4ce35e..59a62bc (risk, resilience, reliability) approved, lineage review-0b311afa020b5533; advisory findings R3-psparse-spaces/R4-001 (ps parse with spaces in path) and R4-002 (0 KB on failed reading) fixed in 36df374.
- L5. Published https://github.com/JuanPE44/avd-slim (public); CI passed on macos-latest, ubuntu-latest, windows-latest.
