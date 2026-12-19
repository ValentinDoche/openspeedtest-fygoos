<div align="center">

<img src="package/ICON_256.PNG" width="96" alt="OpenSpeedTest icon">

# OpenSpeedTest for FygoOS

Test your LAN and Wi-Fi speed against your NAS, right from the FygoOS desktop.

![FygoOS](https://img.shields.io/badge/FygoOS-manual%20install-2f80ed)
![Architectures](https://img.shields.io/badge/arch-arm64%20%7C%20x86--64-555)
![No Docker](https://img.shields.io/badge/Docker-not%20needed-success)
![Go](https://img.shields.io/badge/Go-server-00ADD8?logo=go&logoColor=white)
![OpenSpeedTest](https://img.shields.io/badge/OpenSpeedTest-2.0.9-orange)
[![Release](https://img.shields.io/github/v/release/ValentinDoche/openspeedtest-fygoos?include_prereleases&label=release)](../../releases/latest)

<img src="docs/screenshots/hero.png" width="860" alt="OpenSpeedTest running in a FygoOS window">

</div>

## Features

- **Opens in a FygoOS window** through the system gateway: no port to open, works over HTTPS, FygoOS login required.
- **Optional external access** on a port, for other devices, remote access or a reverse proxy. Turn it on and change the port in the app settings; changes apply within 5 seconds.
- **No Docker**: a small Go server replaces nginx. One package for ARM64 and x86-64.
- **Light theme** by default.

<table>
  <tr>
    <td><img src="docs/screenshots/window-idle.png" alt="Ready to test"></td>
    <td><img src="docs/screenshots/window-results.png" alt="Test results"></td>
  </tr>
  <tr>
    <td align="center"><sub>Ready to test</sub></td>
    <td align="center"><sub>Results</sub></td>
  </tr>
</table>

## Install

1. Download `openspeedtest.fpk` from the [latest release](../../releases/latest), or [build it](#build).
2. In FygoOS, open **App Center → Manual install** and pick the file. The package is unsigned, so FygoOS shows a warning.
3. Choose whether to turn on external access now (you can change it later), then open **OpenSpeedTest** from the desktop.

<table>
  <tr>
    <td width="45%"><img src="docs/screenshots/install.png" alt="Install wizard"></td>
    <td width="55%"><img src="docs/screenshots/app-center.png" alt="OpenSpeedTest in the App Center"></td>
  </tr>
  <tr>
    <td align="center"><sub>Install wizard</sub></td>
    <td align="center"><sub>Installed in the App Center</sub></td>
  </tr>
</table>

## External access

The desktop window uses the FygoOS gateway at `/app/openspeedtest/`, so no port is needed. To reach OpenSpeedTest from another device or through a reverse proxy, open **App Settings → Settings → Edit**, turn on **External access** and pick a port. Changes apply within 5 seconds.

<table>
  <tr>
    <td><img src="docs/screenshots/settings.png" alt="External access settings"></td>
    <td><img src="docs/screenshots/settings-general.png" alt="Gateway access path"></td>
  </tr>
  <tr>
    <td align="center"><sub>External access and port</sub></td>
    <td align="center"><sub>Gateway path, no port</sub></td>
  </tr>
</table>

Behind a reverse proxy, point it to `http://<NAS IP>:<port>` and allow request bodies of at least 35 MB (nginx: `client_max_body_size 35m`), or the upload test fails.

## Build

Requirements: Go, Python 3 and [fnpack](https://developer.fnnas.com/docs/cli/fnpack/).

```bash
FNPACK=/path/to/fnpack ./build.sh
```

Output: `dist/openspeedtest.fpk`, unsigned, for local install.

## Layout

| Path | Content |
|---|---|
| `src/` | Go server: serves the web UI, streams the download test, discards uploads. Listens on `app.sock` for the gateway, and on a TCP port when external access is on. |
| `package/manifest` | App metadata. |
| `package/cmd/` | Lifecycle scripts. `main` starts, stops and checks the server; the callbacks save the settings. |
| `package/wizard/` | Install and settings forms. |
| `package/app/ui/config` | Desktop entry using the FygoOS gateway (`/app/openspeedtest`). |
| `package/app/www/` | OpenSpeedTest web UI. |
| `tools/fixperms.py` | Sets file owners and modes in the `.fpk` (needed when building on Windows). |

## Credits

The web UI in `package/app/www/` is [OpenSpeedTest](https://github.com/openspeedtest/Speed-Test) by OpenSpeedTest™, MIT licensed (see [License.md](package/app/www/License.md)). This repository adds the FygoOS packaging and the server.
