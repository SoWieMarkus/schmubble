# schmubble mobile

Kotlin Multiplatform app for Android (iOS follows). The game rules are not
written again in Kotlin: the Go code of `pkg/` runs inside the app, bound with
gomobile (`core/`).

```
mobile/
├── core/         Go core (package core): JSON API over pkg/rules, pkg/solver, pkg/bot, pkg/match/memstate
├── shared/       KMP module: core access, content registry, database, UI (Compose Multiplatform)
└── androidApp/   Android app: binds the Go core as .aar and bundles the content snapshot
```

## Build

Needs Go, a JDK 17+ (the one of Android Studio works) and the Android SDK
with the NDK (Android Studio → Settings → Android SDK → SDK Tools →
NDK (Side by side)). `local.properties` points to the SDK, Android Studio
writes it.

```bash
make mobile-app    # or: cd mobile && ./gradlew :androidApp:assembleDebug
make mobile-test   # tests of the shared code on the JVM
```

The Gradle build runs two Go steps of its own:

- `:androidApp:goCore` binds `mobile/core` with gomobile to
  `androidApp/build/gomobile/schmubble-core.aar` (arm, arm64, x86_64). gomobile
  and gobind are Go tools of the repository (`go tool gomobile`).
- `:androidApp:contentSnapshot` runs `tools/content_snapshot` and bundles its
  output as `assets/content`: the same manifest and files the server serves
  under `/api/v1/content`.

Both rerun only when their Go sources or assets change.

## How the pieces fit

- **GameCore** (`shared/.../core`): typed Kotlin access to the Go core.
  `NativeCore` mirrors the gomobile binding (JSON strings), each platform
  implements it (`GoNativeCore` on Android). Game states are kept as the
  exact JSON the core wrote (`GameState.json`), so no field gets lost.
- **ContentRegistry** (`shared/.../content`): installs the bundled snapshot
  on the first start, syncs with `GET /api/v1/content/manifest` (ETag) and
  downloads only changed files. Every file is checked against its content
  id before it becomes active. Replaced dictionaries stay installed while
  something refers to them (`collectGarbage`), because games keep the
  dictionary they started with.
- **Languages / Levels**: load the active (or a replaced but still installed)
  dictionary into the core by id, and read the levels of a language.

The app currently opens a diagnostics screen: installed content, content
sync against a server (`http://10.0.2.2:8080` is the host of the emulator,
see `make backend`), and solver and bot game runs on the device.
