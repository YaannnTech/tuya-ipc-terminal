# Changelog

All notable changes to this fork are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions
follow [Semantic Versioning](https://semver.org/). Versions before 0.1.0
are releases of the original project,
[seydx/tuya-ipc-terminal](https://github.com/seydx/tuya-ipc-terminal).

## [Unreleased]

## [0.5.2] - 2026-12-14

### Added

- Discovery of `kscwwsq` cameras (pet feeders with camera, reported by
  @DrSpaldo on a Frienhund ACF180W-C) (#5, #50).

## [0.5.1] - 2026-12-14

### Added

- `TUYA_DEBUG=1` prints device names, categories, product IDs, camera
  classification and redacted device IDs during login and camera discovery,
  and why `cameras refresh` skips a camera whose WebRTC config request
  fails (#47, #48).

## [0.5.0] - 2026-11-27

### Added

- Releases now include binaries for Windows (amd64, arm64) and macOS
  (arm64, amd64) in `SHA256SUMS`, and CI builds all of them. They are
  not signed with a Developer ID or notarized, and have not been run on
  Windows or macOS yet (#28, #44).

### Fixed

- On Windows, `rtsp stop` and `rtsp status` now detect that the server
  has exited even while a handle to it is open, and reject a reused PID
  when its executable name can be read and differs. A new CI job runs the
  Windows process tests on `windows-latest` (#28, #44).
- `rtsp stop` and `rtsp status` compare process identities on Linux, macOS
  and Windows to reduce the risk of accepting a reused PID, falling back
  to the existing checks for older records or when identity is unavailable.
  Windows stops the process through the handle used for the check. CI also
  runs the process tests on `macos-latest` (#43, #45).

## [0.4.0] - 2026-11-25

### Added

- `--yes` / `-y` and `--password-stdin` for `auth add` and `auth refresh`,
  and documented exit codes (2 usage error, 3 login rejected as wrong
  account or password, 4 account exists and not confirmed) for
  non-interactive use (#39, #41).

## [0.3.1] - 2026-11-17

### Fixed

- Send HEVC parameter sets and other small NAL units of `/hd-lan` streams
  as separate RTP packets instead of aggregation packets, so the go2rtc
  live preview (for example in Frigate) no longer shows corrupted video
  (#38).

## [0.3.0] - 2026-11-14

### Added

- Container images for pushes to main, tagged `edge` and `sha-<commit>` (#35).
- `--print-qr-url` for `auth add` and `auth refresh` prints the QR login
  URL as plain text for UIs that render their own QR code (#35).
- Per-stream ICE, WebRTC and MQTT lifecycle diagnostics for investigating
  TURN refresh failures (#11).

### Fixed

- Renew unexpectedly closed HEVC `/hd` camera sessions without disconnecting
  RTSP clients when renewal succeeds (#11).
- Keep connected RTSP PLAY sessions open during idle periods longer than the
  advertised session timeout (#11).
- Bound the MQTT disconnect acknowledgement wait during stream shutdown (#11).
- Reorder RTP-track video packets within a bounded wait and sequence window,
  and drop late or duplicate audio packets without rewriting timestamps (#32).

## [0.2.0] - 2026-11-11

### Added

- Password login diagnostics (diagnostics part of #13): Known Chinese Tuya
  error messages get an English explanation next to the original text,
  failed password logins and password sessions without cameras point to
  QR login (password login does not work for OEM accounts such as
  LittleElf and many others; it worked in a test with a Smart Life
  account), and `TUYA_DEBUG=1` prints the login result fields (redacted)
  for comparing QR and password sessions (#29).

### Changed

- Runtime errors (for example a failed login) no longer print the command
  usage text after the error message (#29).

### Fixed

- A rejected login token request no longer ends in a nil pointer panic
  during password login; the Tuya error is returned instead (#29).

## [0.1.0] - 2026-11-11

First release of the fork, based on the original project's 0.0.6.

### Added

- Prebuilt Linux binaries (amd64, arm64, armv7) with `SHA256SUMS` on each
  release, and a multi-arch container image on
  `ghcr.io/yaannntech/tuya-ipc-terminal` (#8).
- Experimental opt-in `/hd-lan` path for cameras that start an H.264 SD
  stream locally and switch it to HEVC HD on request (LAN peers only),
  reported working on a `ksdjml` peephole camera by @sintech (#21,
  PR #23).
- `rtsp start --address` to choose the RTSP listen address; the default
  stays all interfaces (#6, PR #19).
- Discovery of `cdsxj`, `sp_wnq` (PR #18) and `ksdjml` (video peephole,
  PR #22) cameras.
- `brazil` region and `--country-code` flag for password login (original
  PR #34 by @mpereiradev).
- CI: gofmt, `go mod tidy`, vet, race-enabled tests and multi-arch builds
  on every push and pull request (PR #17).

### Fixed

- RTSP server: No more stream lockups while a camera starts or stops, the
  correct codec per stream (`/hd` or `/sd`), HEVC playback in FFmpeg, VLC
  and go2rtc, RTP over UDP to clients on other hosts, case-insensitive
  camera paths, dead clients are dropped, and data races fixed.
- `/sd` streams on H.264 cameras no longer hang on startup (original PR #28
  by @oeretana).
- WebRTC bridge: Early ICE candidates are held until the answer arrives, a
  30 s start timeout, no leaked WebRTC/MQTT connections after a failure,
  RTSP clients reconnect after a stream fails, and errors are no longer
  reported as success.
- Stopping the server no longer hangs on pending Tuya API requests (#9,
  PR #16).
- Talkback: The camera speaker is unmuted with the first talkback packet
  and muted again when the last talking client leaves, and the talkback
  track no longer has a data race (#1, #4, PR #24).
- Video RTP timestamps that some cameras send 1000x too fast are
  corrected, with `TUYA_VIDEO_TS_DIVISOR` as an override (#12, PR #25).
- `rtsp stop`, `rtsp status` and `--daemon` work.
- `--version` reports the release version; `build.sh` passed a version
  flag the binary did not use (#8).

### Changed

- Updated dependencies (pion/webrtc 4.2, pion/dtls 3.1, paho MQTT 1.5.1,
  current `golang.org/x` modules), which fixes the vulnerabilities
  `govulncheck` reported. Building needs Go 1.26 or newer.

[Unreleased]: https://github.com/YaannnTech/tuya-ipc-terminal/compare/v0.5.2...HEAD
[0.5.2]: https://github.com/YaannnTech/tuya-ipc-terminal/compare/v0.5.1...v0.5.2
[0.5.1]: https://github.com/YaannnTech/tuya-ipc-terminal/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/YaannnTech/tuya-ipc-terminal/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/YaannnTech/tuya-ipc-terminal/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/YaannnTech/tuya-ipc-terminal/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/YaannnTech/tuya-ipc-terminal/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/YaannnTech/tuya-ipc-terminal/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/YaannnTech/tuya-ipc-terminal/releases/tag/v0.1.0
