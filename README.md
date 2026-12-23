<div align="center">

<img src="package/ICON_256.PNG" width="96" alt="OpenSpeedTest icon">

# OpenSpeedTest for FygoOS

[OpenSpeedTest](https://openspeedtest.com) measures the speed between your device and your NAS, over Wi-Fi or cable. It does not test your internet connection: for that, use [Speedtest for FygoOS](https://github.com/ValentinDoche/speedtest-fygoos). This package installs OpenSpeedTest on FygoOS (fnOS), without Docker.

[![Release](https://img.shields.io/github/v/release/ValentinDoche/openspeedtest-fygoos?label=release)](../../releases/latest)
[![Support me on Ko-fi](https://img.shields.io/badge/Ko--fi-Support_me-2EA44F?logo=kofi&logoColor=white)](https://ko-fi.com/valentindoche/donate)

<img src="docs/screenshots/hero-2.0.9-8.png" width="860" alt="OpenSpeedTest running in a FygoOS window">

</div>

## Features

- Opens in a window on the FygoOS desktop, for every FygoOS user.
- Closed to your network by default.
- Can be opened to other devices if you want.
- Follows the light or dark theme of FygoOS.
- Works on ARM64 and x86-64 NAS, with the same package.

<table>
  <tr>
    <td width="50%"><img src="docs/screenshots/window-idle-2.0.9-8.png" alt="Ready to test"></td>
    <td width="50%"><img src="docs/screenshots/window-results-2.0.9-8.png" alt="Results"></td>
  </tr>
  <tr>
    <td align="center"><sub>Ready to test</sub></td>
    <td align="center"><sub>Results</sub></td>
  </tr>
</table>

## Install

You need **FygoOS 1.2.1010 or later** (System Settings → Device Information shows your version).

1. Download `openspeedtest.fpk` from the [latest release](../../releases/latest).
2. In FygoOS, open **App Center → Manual Install** and pick the file. FygoOS shows a warning because the package is not signed.
3. Choose the port and whether to turn on External access. You can change both later.
4. Open **OpenSpeedTest** from the desktop and start the test.

<table>
  <tr>
    <td width="50%"><img src="docs/screenshots/install-2.0.9-8.png" alt="Install form"></td>
    <td width="50%"><img src="docs/screenshots/app-center-2.0.9-8.png" alt="OpenSpeedTest in the App Center"></td>
  </tr>
  <tr>
    <td align="center"><sub>Install form</sub></td>
    <td align="center"><sub>OpenSpeedTest in the App Center</sub></td>
  </tr>
</table>

## Who can open OpenSpeedTest

After the install, every FygoOS user can open OpenSpeedTest from the desktop. Unless you turned on External access, nothing is open on your network.

To open it from other devices, go to **App Center → Installed → OpenSpeedTest → App Settings**, then **Settings → Edit**, and turn on **External access**. Then go to `http://<NAS IP>:3000`, for example `http://192.168.1.20:3000`. OpenSpeedTest has no login: anyone on your network can then run a test.

| | External access off | External access on |
|---|---|---|
| FygoOS desktop | Yes | Yes |
| Other apps on the NAS (not in Docker), at `http://127.0.0.1:3000` | Yes | Yes |
| Other devices on your network | No | Yes |

<table>
  <tr>
    <td width="50%"><img src="docs/screenshots/settings-2.0.9-8.png" alt="External access and port"></td>
    <td width="50%"><img src="docs/screenshots/settings-general-2.0.9-8.png" alt="Address in FygoOS, no port"></td>
  </tr>
  <tr>
    <td align="center"><sub>External access and port</sub></td>
    <td align="center"><sub>Address in FygoOS, no port</sub></td>
  </tr>
</table>

### Other settings

You find these in the same place, **App Center → Installed → OpenSpeedTest → App Settings**, then **Settings → Edit**:

- **Port**: 3000 by default. Change it if another app already uses it.
- **Desktop icon opens**: a FygoOS window, or a new browser tab. The tab only works with External access on.

### Reverse proxy

To use OpenSpeedTest from the internet, put a reverse proxy with HTTPS in front of it:

- Native proxy on the NAS (not in Docker): point it to `http://127.0.0.1:3000`. External access can stay off.
- Proxy on another device, or in Docker with its own network: turn on External access and point it to `http://<NAS IP>:3000`.
- In both cases, allow uploads of at least 35 MB, or the upload test fails (nginx: `client_max_body_size 35m`).

### Security

- Port 3000 uses HTTP, without encryption. On the internet, only use it through a reverse proxy with HTTPS.
- The FygoOS window shares its address with FygoOS, so a security flaw in OpenSpeedTest could reach your FygoOS session. Opening OpenSpeedTest in a new browser tab lowers this risk, but does not remove it. The tab needs External access on.

## Updates

OpenSpeedTest does not update by itself.

- To be told about new versions, sign in to GitHub and choose **Watch → Custom → Releases** at the top of this page.
- To update, download the new `openspeedtest.fpk` from the [latest release](../../releases/latest) and install it over the old one, with **App Center → Manual Install**. Your settings are kept.

## For developers

### Build

You need Go, Python 3, curl and [fnpack](https://developer.fnnas.com/docs/cli/fnpack/).

```bash
FNPACK=/path/to/fnpack ./build.sh
```

The result is `dist/openspeedtest.fpk`. The script downloads the official OpenSpeedTest web files, checks them against `www.sha256` and builds the server. For a new OpenSpeedTest version, run `tools/pin-www.sh <version>` first.

### How it works

A small Go server replaces the nginx server of the official version. It sends the web page and the test data, and throws away what you upload. The [gateway-fygoos](https://github.com/ValentinDoche/gateway-fygoos) library connects it to the FygoOS window and to port 3000.

| Path | Content |
|---|---|
| `package/` | What FygoOS installs: app details, start and stop scripts, settings forms, icons. |
| `src/` | The Go server and its tests (`go test ./...`). |
| `www.sha256` | The OpenSpeedTest version and the checksums of its files. |
| `tests/integration.sh` | Installs and runs the package, then checks it. |
| `tools/` | `fixperms.py`, used by `build.sh`, and `pin-www.sh` for new versions. |
| `.github/workflows/release.yml` | On a version tag: builds, tests and publishes the package, then renews the images of this page. |
| `.github/workflows/check-upstream.yml` | Checks for new versions of OpenSpeedTest and gateway-fygoos, and for known vulnerabilities in the server. |
| `.github/workflows/issue.yml` | Opens, comments, closes and reopens issues for Claude. |

`check-upstream.yml` runs every 8 hours, and opens an issue when there is a new OpenSpeedTest version.

The release also tests the package on a real FygoOS, in a virtual machine. These test scripts, and the workflows shared with the other packages, are in [ci-fygoos](https://github.com/ValentinDoche/ci-fygoos).

## Credits

[OpenSpeedTest](https://github.com/openspeedtest/Speed-Test) is made by OpenSpeedTest™ (MIT license). This package contains the unmodified official web files and their license. This repository adds the server and what FygoOS needs.
