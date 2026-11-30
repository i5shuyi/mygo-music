The receiver engine, protocol implementation, and supporting packages are from
[saundo](https://github.com/4202217/saundo/tree/3adb921849e9635284db7b03233d514abbd81120),
GPL-3.0-only. See LICENSE, LICENSES and NOTICE. The desktop app and assets
are omitted. The local additions are the player PCM input in
internal/engine/player_input.go, macOS native Bonjour browsing in
internal/discovery/bonjour_darwin.go, and the musicoutput facade.
