# avd-slim

Make an Android emulator use a lot less memory on your machine.

A stock Android Virtual Device (AVD) is set up like a flagship phone: 4 GB of
RAM, a 1080p screen, four cores, and a Quick Boot snapshot. On top of that it
runs YouTube, Maps, Gmail, Photos, the Google app and other background services
you don't need while you build an app. Together those can take 8 GB of your
host's RAM. avd-slim trims all of it, keeps a backup, and can undo every change.

Inspired by [simslim](https://github.com/MobAI-App/simslim), which does the
same for iOS simulators.

## Numbers

One AVD (Pixel-class, Android 14 `google_apis` arm64) on a 16 GB Apple M1
host, measured with `avd-slim measure` after boot settled:

| | Stock | Slim |
|---|---|---|
| Guest RAM | 4096 MB | 2048 MB |
| Screen | 1080×2400 @440 | 720×1600 @320 |
| Cores | 4 | 2 |
| Boot | Quick Boot snapshot | cold boot |
| Background Google apps | running | 18 disabled |
| **Host memory (phys_footprint)** | **8.01 GB** | **4.73 GB** |

Starting that slim AVD with `avd-slim boot` instead of the plain emulator
takes it further (cold boot, 90 s settle, no app open):

| Start | Real guest RAM | Host memory |
|---|---|---|
| `emulator -gpu auto` (config asks for 2048 MB) | 2560 MB | 4.64 GB |
| `avd-slim boot --ram 2048 --gpu auto` | 2048 MB | 4.00 GB |
| `avd-slim boot --gpu auto` | 1536 MB | 3.22 GB |
| `avd-slim boot` (1536 MB, `-gpu host`) | 1536 MB | **3.13 GB** |

Your numbers will vary with the system image, the GPU mode, and what your app
does.

## Install

```sh
go install github.com/JuanPE44/avd-slim/cmd/avd-slim@latest
```

Or download a binary for macOS, Linux or Windows from
[Releases](https://github.com/JuanPE44/avd-slim/releases).

You need the Android SDK with `platform-tools` (for `adb`). avd-slim finds it
through `ANDROID_HOME` / `ANDROID_SDK_ROOT`, the default SDK location of your
OS, or `adb` on your `PATH`. Set `AVD_SLIM_ADB` to point at a specific `adb`.

## Usage

```sh
avd-slim list                   # AVDs with RAM, cores, screen, boot mode
avd-slim tune Pixel_8           # lighter hardware profile (AVD must be off)
avd-slim tune Pixel_8 --ram 3072 --cores 4   # pick your own values
avd-slim tune Pixel_8 --dry-run # show the changes, write nothing
avd-slim restore Pixel_8        # back to the original config.ini
avd-slim boot Pixel_8           # start it with 1536 MB of guest RAM

# boot the emulator, then:
avd-slim categories             # what debloat can turn off
avd-slim debloat                # disable background Google apps
avd-slim debloat --except media # keep YouTube & co.
avd-slim rebloat                # turn them all back on
avd-slim measure                # host memory of each running emulator
```

With more than one emulator running, pass `--serial emulator-5554` to
`debloat` and `rebloat`.

### tune

`tune` edits the AVD's `config.ini`. Defaults:

| Flag | Default | Key in config.ini |
|---|---|---|
| `--ram` | 2048 | `hw.ramSize` |
| `--width`, `--height` | 720, 1600 | `hw.lcd.width`, `hw.lcd.height`, and `skin.name` when it is a `WxH` size (it overrides `hw.lcd.*`) |
| `--density` | 320 | `hw.lcd.density` |
| `--cores` | 2 | `hw.cpu.ncore` |
| cold boot (`--snapshot-boot` to keep Quick Boot) | on | `fastboot.forceColdBoot`, `fastboot.forceFastBoot` |

The first `tune` copies the original file to `config.ini.avd-slim.bak`. Later
runs keep that copy, so `restore` always goes back to what you had before
avd-slim. Both commands refuse to touch an AVD that is running, because the
emulator only reads `config.ini` at boot.

When the RAM you ask for is below 2560 MB, `tune` ends with a note pointing
at `boot`, because the plain emulator would raise it back (see below).

After you change the RAM, the old Quick Boot snapshot (`snapshots/` in the AVD
folder, often several GB) can no longer be loaded. You can delete it to get the
disk space back.

### boot

The emulator enforces its own minimum guest RAM (2560 MB on Android 14
images). A smaller `hw.ramSize` or `-memory` is raised back up, with only an
"Increasing RAM size" line in the log. So `tune --ram 2048` alone gives you a
2560 MB guest.

`boot` starts the emulator with `-lowram`, which lifts that minimum, plus
`-memory` and `-gpu host`:

```sh
avd-slim boot Pixel_8                    # 1536 MB, -gpu host
avd-slim boot Pixel_8 --ram 2048         # more headroom for heavy apps
avd-slim boot Pixel_8 --headless --port 5554
avd-slim boot Pixel_8 -- -wipe-data      # anything after -- goes to the emulator
avd-slim boot Pixel_8 --dry-run          # print the emulator command
```

It runs in the foreground, like `emulator` itself; stop it with Ctrl-C or
`adb emu kill`. If a signal kills the emulator, `boot` names it
(`emulator stopped: signal: killed`) and exits 1. Each MB of guest RAM cost about 1.6 MB of host memory in our
measurements, which is why this is the biggest saving.

| Flag | Default | Emulator flag |
|---|---|---|
| `--ram` | 1536 | `-memory`, with `-lowram` |
| `--gpu` | `host` | `-gpu`. `auto` picked software rendering on our Mac and cost ~100-235 MB more. Use `swiftshader_indirect` on machines without a GPU |
| `--headless` | off | `-no-window` |
| `--port` | emulator's choice | `-port`, 5554 to 5682 |

`-no-boot-anim` and `-no-audio` are always passed.

With 1536 MB and Google Play Services, Android has about 450 MB available
after boot and leans on its compressed swap. If your app gets killed or the
UI stutters, raise `--ram`.

These are launch flags, so they only apply when the emulator is started this
way. Android Studio's Device Manager and other launchers use their own.

### debloat

`debloat` runs `pm disable-user --user 0` on the packages listed by
`avd-slim categories`, and only on those. It skips packages your image does not
ship and ones already disabled, so running it twice is safe. `rebloat` runs
`pm enable` on the same list and leaves every other package alone.

| Category | What it turns off |
|---|---|
| `accessibility` | TalkBack |
| `assistant` | Google app, Android System Intelligence, text-to-speech |
| `background` | Digital Wellbeing, Android Auto, feedback, setup and restore helpers |
| `google-apps` | Maps, Gmail, Drive, Calendar, Meet, Keep |
| `media` | YouTube, YouTube Music, Photos, Play Movies |

Never touched: Google Play Services, Chrome, WebView, the launcher, the
keyboard, and Messages. Logins, Expo, web views and SMS verification codes
depend on them.

Disabled apps survive reboots. A wipe (`-wipe-data`, or "Wipe Data" in Android
Studio) brings them back; run `debloat` again.

### measure

`measure` finds every `qemu-system-*` process and reports the number your OS's
task manager shows:

| OS | Figure |
|---|---|
| macOS | `phys_footprint` from `footprint` (Activity Monitor's Memory column); RSS if `footprint` is missing |
| Linux | `VmRSS` from `/proc/<pid>/status` |
| Windows | working set from `Win32_Process` (Task Manager) |

## What you lose

- Less RAM: very heavy apps, or many apps open at once, may get killed sooner.
  Go back up with `--ram 3072` if you see it.
- `boot` turns sound off and uses 1536 MB, which is tight next to Google Play
  Services.
- A smaller screen: layouts are tested at 720×1600 @320 instead of a 1080p
  phone. Use `--width/--height/--density` for the device you care about.
- Cold boot is slower to start than Quick Boot (roughly 20–40 s instead of a
  few seconds). Use `--snapshot-boot` if you restart the emulator often.
- Disabled apps can't be opened until you run `rebloat`.

## Development

```sh
go test ./...
```

The CLI tests run the real binary against a temporary AVD folder, and the test
binary itself acts as a fake `adb`. No emulator is needed.

## License

MIT
