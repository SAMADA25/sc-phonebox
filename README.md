# sc-phonebox

[![build](https://github.com/SAMADA25/sc-phonebox/actions/workflows/build.yml/badge.svg)](https://github.com/SAMADA25/sc-phonebox/actions/workflows/build.yml)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/SAMADA25/sc-phonebox/badge)](https://scorecard.dev/viewer/?uri=github.com/SAMADA25/sc-phonebox)

**A Star Citizen panel on your phone**: live ship status and more than 100 action keys, with
[PhoneBox](https://github.com/ersinkoc/phonebox). The idea of the official StarDeck, without a Stream Deck.

![Flight page: gauges, warning lights and ship keys](docs/flight.png)

> Free, independent fan project, neither endorsed nor supported by Roberts Space Industries or Cloud Imperium Games.
> Screenshots are from demo mode. **Not yet tried with the real game**: feedback is welcome in the
> [issues](https://github.com/SAMADA25/sc-phonebox/issues).

## What it does

- **Seven tabs**: Flight, Ship, On foot, Mining, Salvage, Scan and Emotes. In **Auto** mode, the tab follows what you are doing.
- **Keys that show the real state**: landing gear, lights, shields, doors, SCM / NAV, quantum spool and more.
- **Live data**: speed, altitude, shields, hull, fuel, warning lights, quantum travel, vitals, contract, CrimeStat.
- **No key bindings to set up**: actions go through the game's official Telemetry API.
- **Long press** for eject, self-destruct and jettison.

| Ship | On foot | Emotes |
|---|---|---|
| ![Ship tab](docs/ship.png) | ![On foot tab](docs/on-foot.png) | ![Emotes tab](docs/emotes.png) |

## What you need

- Star Citizen **Alpha 5.0** or later, on a Windows 10 or 11 PC
- [PhoneBox](https://github.com/ersinkoc/phonebox/releases/latest) on that PC and on your phone, already paired

## Install

1. Download **`sc-phonebox-windows.zip`** from the [latest release](https://github.com/SAMADA25/sc-phonebox/releases/latest) and extract it.
2. Double-click **`sc-phonebox.exe`**. It adds the page to PhoneBox, then starts with Windows, with no window.
3. In the game, open **Options › Comms, FOIP, VR & Head Tracking** and set these to **Yes**:
   - **Game Telemetry**
   - **Game Telemetry Actions**
4. On your phone, open the **Star Citizen** page. The dot at the top left turns green when it is connected.

The program is not code-signed, so Windows may say "Windows protected your PC". Choose *More info › Run anyway*, or
[build it yourself](#build).

**To update**, download the new version and double-click it.

## Using it

| You see | It means |
|---|---|
| Orange key | The system is on |
| Blinking orange key | In progress: gear deploying, quantum drive aligning… |
| Dimmed key, "Not fitted" | Your ship does not have that system |
| Red key, "Hold" | Keep your finger on it for a little over a second |
| Red border and a message | The game refused the action, with the reason |

Tap **Auto** to stop the tab from following what you do, or to make it follow again.

## Troubleshooting

| Message | What to do |
|---|---|
| Waiting for sc-phonebox, sc-phonebox stopped | Run `sc-phonebox.exe` again |
| Game not detected | Start the game and check **Game Telemetry** |
| Passphrase missing or refused | Copy the one from the game's options into `"passphrase"` in `%APPDATA%\sc-phonebox\config.json` |
| Actions disabled in the game | Check **Game Telemetry Actions** |
| Not available here | Normal: the action does not exist in your situation, such as a ship action on foot |

The log is `%LOCALAPPDATA%\sc-phonebox\log.txt`. Attach it to your [issue](https://github.com/SAMADA25/sc-phonebox/issues) if needed.

## Limits

- No combat actions: the game does not offer them to applications.
- A key sends a single action, only when you press it. No macros, no automation.
- The Telemetry API can change from one game version to the next.

## Your data

The game sends its state to this program, which hands it to PhoneBox on the same PC, then to your phone. Nothing goes to
the internet, and the program keeps no play history. The passphrase is read from the game profile and is never shown or
logged. Questions about your data? Open an [issue](https://github.com/SAMADA25/sc-phonebox/issues).

## Uninstall

1. Remove `sc-phonebox` from the Windows startup apps, then end it in Task Manager.
2. Delete the folders `%LOCALAPPDATA%\sc-phonebox` and `%APPDATA%\sc-phonebox`.
3. In the PhoneBox settings, delete the *Star Citizen* page and the *Star Citizen (page)* shortcut.

## Advanced options

`config.json` accepts:

| Key | Purpose | Default |
|---|---|---|
| `game` | Game address. The connection is not encrypted: stay on this PC or a network you trust. | `127.0.0.1:2942` |
| `passphrase` | Empty = read from the game profile | empty |
| `gameDir` | The game's `LIVE` folder, if it is not found by itself | empty |
| `phonebox` | PhoneBox address | `http://127.0.0.1:8765` |

To see the page without the game, end the program in Task Manager first, then run `sc-phonebox.exe demo` in a terminal.
`demo mining` stays on one situation (`flight`, `quantum`, `mining`, `foot`).

**Linux**: `sc-phonebox install` adds the page, `sc-phonebox serve` connects to the game.

## Build

With [Go](https://go.dev/dl/):

```sh
go test .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags '-s -w -H windowsgui' -o dist/sc-phonebox.exe .
```

The keys are described in `ui/page.js` (`PAGES`). `actions.txt` sets their numbers: only append to it.
Pushing a `v*` tag builds and publishes a new version.

## Security

Every version goes through CodeQL, gosec, semgrep, govulncheck, gitleaks and zizmor, and is published only if the checks
pass. Dependencies are checked again every week. Every release comes with its component list (SBOM).

To check that your download really comes from this repository, with [GitHub CLI](https://cli.github.com):

```sh
gh attestation verify sc-phonebox-windows.zip --repo SAMADA25/sc-phonebox
```

Found a vulnerability? See [SECURITY.md](SECURITY.md).

## Third-party licences

- `proto/`, the code generated in `telemetry/` and the `actions.txt` list come from
  [StarDeck](https://github.com/cig-oss/sc-stardeck-plugin), under [RSI's terms](LICENSE-RSI.txt): free, non-commercial use, for
  Star Citizen only. `actions.txt` was reduced to the action names.
- [Lucide](https://lucide.dev) icons, ISC licence (`ui/LICENSE-lucide.txt`).
