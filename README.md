<div align="center">

<img src="package/ICON_256.PNG" width="96" alt="OpenSpeedTest icon">

# OpenSpeedTest for FygoOS

Test your LAN and Wi-Fi speed against your NAS, right from the FygoOS desktop.

[![Release](https://img.shields.io/github/v/release/ValentinDoche/openspeedtest-fygoos?include_prereleases&label=release)](../../releases/latest)

<img src="docs/screenshots/hero.png" width="860" alt="OpenSpeedTest running in a FygoOS window">

</div>

## Features

- **Opens in a FygoOS window** through the system gateway: no port to open, works over HTTPS, FygoOS login required.
- **Port on the NAS itself** at `http://127.0.0.1:<port>`, always on.
- **Optional external access** on the same port, for other devices, remote access or a reverse proxy, and the choice to open the desktop icon in a FygoOS window or a new browser tab. Changes apply within 5 seconds.
- **No Docker**: a small Go server replaces nginx. One package for ARM64 and x86-64.
- **Follows the FygoOS theme**, light or dark, and switches live. Light when opened outside FygoOS.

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
3. Pick the port and whether to turn on external access (you can change both later), then open **OpenSpeedTest** from the desktop.

<table>
  <tr>
    <td width="45%"><img src="docs/screenshots/install.png" alt="Install wizard"></td>
    <td width="55%"><img src="docs/screenshots/app-center-2.0.9-2.png" alt="OpenSpeedTest in the App Center"></td>
  </tr>
  <tr>
    <td align="center"><sub>Install wizard</sub></td>
    <td align="center"><sub>Installed in the App Center</sub></td>
  </tr>
</table>

## Port and external access

The desktop window uses the FygoOS gateway at `/app/openspeedtest/`, so it needs no port. OpenSpeedTest also has a port (default 3000), set in **App Settings → Settings → Edit**:

- **External access off**: the port only answers on the NAS itself (`http://127.0.0.1:<port>`).
- **External access on**: other devices, remote access or a reverse proxy can reach OpenSpeedTest on the port. You can then choose whether the desktop icon opens a FygoOS window or a new browser tab.

Changes apply within 5 seconds.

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
| `src/` | Go server: serves the web UI, streams the download test, discards uploads. Listens on `app.sock` for the gateway, and on the TCP port (localhost only unless external access is on). |
| `package/manifest` | App metadata. |
| `package/cmd/` | Lifecycle scripts. `main` starts, stops and checks the server; the callbacks save the settings. |
| `package/wizard/` | Install and settings forms. |
| `package/app/ui/config` | Desktop entry using the FygoOS gateway (`/app/openspeedtest`). |
| `package/app/www/` | OpenSpeedTest web UI. |
| `tools/fixperms.py` | Sets file owners and modes in the `.fpk` (needed when building on Windows). |

## Credits

The web UI in `package/app/www/` is [OpenSpeedTest](https://github.com/openspeedtest/Speed-Test) by OpenSpeedTest™, MIT licensed (see [License.md](package/app/www/License.md)). This repository adds the FygoOS packaging and the server.
