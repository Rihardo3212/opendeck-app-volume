<div align="center">

<img src="docs/logo.png" width="88" alt="App Volume logo">

# App Volume

**A per-app volume mixer on your stream controller.**

An [OpenDeck](https://github.com/nekename/OpenDeck) plugin for Windows that puts the apps playing sound right on your keys.
Press a key to pick an app, turn a knob to change its volume.

[![License: MIT](https://img.shields.io/badge/license-MIT-4ADE80.svg)](LICENSE)
![Platform: Windows 10/11](https://img.shields.io/badge/platform-Windows%2010%2F11-0078D4.svg)
![OpenDeck plugin](https://img.shields.io/badge/OpenDeck-plugin-6366F1.svg)
![Go](https://img.shields.io/badge/go-1.24-00ADD8.svg)

<img src="docs/keys.png" width="488" alt="Six keys: Spotify selected at 62%, Discord at 35%, Firefox at 100%, Steam muted and two empty slots">

</div>

## What it does

Windows has a volume mixer for every app, but it's buried in Settings. App Volume shows the apps that are
**currently playing sound** on your keys, with their own icons, so changing one app's volume is a key press and a knob turn away.

| | Feature | How |
|---|---|---|
| 🔊 | **Apps on your keys** | App Slot keys fill up from the top-left with the apps that are playing sound, using each app's own icon |
| 👆 | **Press to pick** | Press a key to select that app (white dashed border), press it again to mute it |
| 🎛️ | **Turn to change** | Turn the **Selected App Volume** knob to change the selected app's volume, press the knob to mute |
| 💯 | **Volume at a glance** | Each key shows the app's volume in the corner, and a red **MUTE** badge when it's muted |
| 🖥️ | **Master volume** | An optional knob for the whole computer's volume, with the Windows volume popup so you see the level |
| 🧲 | **Keys don't jump around** | An app stays on its key for 30 seconds after it goes quiet, so pausing a song doesn't reshuffle your keys |
| 🎚️ | **Your step size** | Choose how many % each knob tick or key press changes, in the action's settings in OpenDeck |

## Principles

- **100% local.** The plugin only talks to OpenDeck on your own PC. No network requests, no accounts, no telemetry.
- **Uses the Windows mixer.** Volumes and mutes are the same ones you see in Windows' volume mixer, so they stay in sync both ways.
- **One small `.exe`.** No runtime to install, nothing running in the background except while OpenDeck is open.
- **Standard Stream Deck SDK.** Built and tested with an **Ajazz AKP03E (rev. 2)** and the [opendeck-akp03](https://github.com/4ndv/opendeck-akp03) device plugin, and it should work with any device OpenDeck supports.

## Install

1. Download `AppVolume-OpenDeck-plugin.zip` from the [Releases](https://github.com/Rihardo3212/opendeck-app-volume/releases) page.
2. In OpenDeck open **Plugins › Install from file** and pick the zip (don't unzip it).
3. Drag **App Slot** onto the keys you want to use for apps.
4. Drag **Selected App Volume (knob)** onto a knob.

## Actions

| Action | Where | What it does |
|---|---|---|
| **App Slot** | Key | Shows an app that's playing sound. Press to select, press again to mute. |
| **Selected App Volume (knob)** | Knob | Turn to change the selected app's volume (2% per tick by default). Press to mute. |
| **Master Volume (knob)** | Knob | Turn to change the computer's overall volume (default output device). Press to mute. Shows the Windows volume popup. |
| **Selected App Volume Up / Down** | Key | Changes the selected app's volume (5% per press by default). |
| **Selected App Mute** | Key | Mutes or unmutes the selected app. |

## Good to know

- **Apps are grouped per program.** A program with several audio sessions, on any active output device, shows up as one key.
- **More apps than keys?** The extra apps wait until a key frees up. Add more App Slot keys, or put them on their own page.
- **Pages work.** Switching pages in OpenDeck redraws the slots once the switch is done, so keys always show the right apps.

## Build from source

Requires [Go](https://go.dev) 1.24+. It cross-compiles from any OS:

```sh
git clone https://github.com/Rihardo3212/opendeck-app-volume.git
cd opendeck-app-volume
./build.sh                            # builds appvolume.exe and dist/AppVolume-OpenDeck-plugin.zip
```

On Linux and macOS the plugin runs with a fake audio backend, which is handy for testing:

```sh
go build -o appvolume .
go run ./tools/fakehost ./appvolume out.png   # imitates OpenDeck and renders the keys to out.png
```

## Project layout

```
main.go                   talks to OpenDeck: keys, knobs, which app goes on which key
audio.go                  audio worker that polls the mixer and runs volume changes
audio_windows.go          Windows audio sessions, volumes, mutes and master volume
icon_windows.go           reads each app's icon from its .exe
audio_fake.go             made-up apps for testing on other systems
render/                   draws the key images
plugin/…sdPlugin/         manifest, property inspector and action images
tools/genimg              generates the action images
tools/fakehost            imitates OpenDeck for testing
tools/preview, docimg     render key previews and the images in this README
```

## License

App Volume is released under the [MIT License](LICENSE).
App Volume is not affiliated with OpenDeck, Elgato or Ajazz.
