# Changelog

## 2.0.9-10

OpenSpeedTest 2.0.9 ([upstream release notes](https://github.com/openspeedtest/Docker-Image/releases/tag/v2.0.9)).

### Core

- Shared gateway updated: gateway-fygoos v1.4.1, no visible change in this app. ([268b058](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/268b058))

## 2.0.9-9

OpenSpeedTest 2.0.9 ([upstream release notes](https://github.com/openspeedtest/Docker-Image/releases/tag/v2.0.9)).

### Fixes

- The "Desktop icon opens" option is removed: the icon always opens the FygoOS window. On FygoOS 1.2.1202, changing this option did not change the icon of another package built the same way (Sonarr); this was not tested with OpenSpeedTest. The address with the port still works in a browser when External access is on. ([df215a9](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/df215a9))
- An upgrade no longer rewrites the saved settings (port and External access). ([232f3a3](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/232f3a3))

### Core

- Shared gateway updated: gateway-fygoos v1.3.0, no visible change in this app. ([36e904d](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/36e904d))

## 2.0.9-8

OpenSpeedTest 2.0.9 ([upstream release notes](https://github.com/openspeedtest/Docker-Image/releases/tag/v2.0.9)).

### Fixes

- The install form and the app settings say that External access opens the app without a login; the app settings also say that a new browser tab needs External access. ([dbb6c03](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/dbb6c03))
- The reverse proxy note in the App Center asks for External access only when the proxy needs it: on another device, or in Docker with its own network. ([ac4a5ad](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/ac4a5ad))
- A port already used by another program is refused in the app settings, even when it is the saved one. ([4bb898f](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/4bb898f))
- Going back to the previous port right after changing it is no longer refused. ([4bb898f](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/4bb898f))
- A failed start is reported as an error, even after the server was killed. ([902fee7](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/902fee7))
- The app is shown as running when its folder is reached through a symbolic link. ([902fee7](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/902fee7))
- The checksum in the package matches its content. ([bbeac14](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/bbeac14))

### CI/CD

- The build packs only the OpenSpeedTest files whose checksum is verified. ([cc45357](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/cc45357))

## 2.0.9-7

OpenSpeedTest 2.0.9 ([upstream release notes](https://github.com/openspeedtest/Docker-Image/releases/tag/v2.0.9)).

### Core

- Security update of the shared gateway: gateway-fygoos v1.2.1. ([7e58355](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/7e58355))

## 2.0.9-6

OpenSpeedTest 2.0.9 ([upstream release notes](https://github.com/openspeedtest/Docker-Image/releases/tag/v2.0.9)).

### Fixes

- The upload test works when another OpenSpeedTest page tests this server with `?Host=`. ([6d26123](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/6d26123))
- An upload of more than 35 MB is refused with an error (413) instead of being reported as successful. ([5b4e2f8](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/5b4e2f8))
- The options in the address (`?Run`, `?Host=`, `?Test=`) are kept when the final slash is missing. ([3bc4f03](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/3bc4f03))

### Core

- Built with Go 1.27.5; Go 1.24, used until now, no longer gets security fixes. ([6dbf4a5](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/6dbf4a5))
- Shared gateway updated: gateway-fygoos v1.2.0, no visible change in this app. ([72b85f8](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/72b85f8))

### CI/CD

- The Go tests run before each release. ([bf5d614](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/bf5d614))
- The integration test checks the speed test itself: download, upload and served page. ([3495f89](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/3495f89))
- A scheduled check looks for known vulnerabilities in the Go code and opens an issue when it finds one. ([0501501](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/0501501))
- Files keep LF line endings on Windows. ([272608d](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/272608d))
- The shared workflows moved to ci-fygoos. ([09b4bda](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/09b4bda))

## 2.0.9-5

OpenSpeedTest 2.0.9 ([upstream release notes](https://github.com/openspeedtest/Docker-Image/releases/tag/v2.0.9)).

### Fixes

- Installation on FygoOS 1.2.1010, which refused the package. ([7b01091](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/7b01091))
- External access is shown as off in the install form when it is off. ([7b01091](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/7b01091))

### CI/CD

- Releases are published only after an install, an upgrade and a new install on FygoOS. ([5719e37](https://github.com/ValentinDoche/openspeedtest-fygoos/commit/5719e37))
