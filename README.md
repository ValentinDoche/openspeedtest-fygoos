# OpenSpeedTest for FygoOS

A FygoOS (fnOS) App Center package for [OpenSpeedTest](https://openspeedtest.com): test your LAN and Wi-Fi speed against your NAS.

- Opens in a FygoOS window through the system gateway: no port, works over HTTPS, FygoOS login required.
- Optional external access on a port, for other devices, remote access or a reverse proxy. Turn it on and pick the port in the app settings; changes apply within 5 seconds.
- No Docker: a small Go server replaces nginx. One package for ARM64 and x86-64.
- Light theme by default.

## Build

Requirements: Go, Python 3, and [fnpack](https://developer.fnnas.com/docs/cli/fnpack/).

```bash
FNPACK=/path/to/fnpack ./build.sh
```

Output: `dist/openspeedtest.fpk` (unsigned, for local install). Install it from App Center → Manual install.

## Layout

| Path | Content |
|---|---|
| `src/` | Go server: serves the web UI, streams the download test, discards uploads. Listens on `app.sock` for the gateway and on a TCP port when enabled. |
| `package/manifest` | App metadata. |
| `package/cmd/` | Lifecycle scripts. `main` starts, stops and checks the server; the callbacks save the settings. |
| `package/wizard/` | Install and settings forms. |
| `package/app/ui/config` | Desktop entry using the FygoOS gateway (`/app/openspeedtest`). |
| `package/app/www/` | OpenSpeedTest web UI. |
| `tools/fixperms.py` | Sets file owners and modes in the `.fpk` (needed when building on Windows). |

## Reverse proxy

Point it to `http://<NAS IP>:<port>` and allow request bodies of at least 35 MB (nginx: `client_max_body_size 35m`), or the upload test fails.

## Credits

The web UI in `package/app/www/` is [OpenSpeedTest](https://github.com/openspeedtest/Speed-Test) by OpenSpeedTest™, MIT licensed (see `package/app/www/License.md`). This repository only adds the FygoOS packaging and the server.
