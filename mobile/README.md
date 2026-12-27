# schmubble mobile

Kotlin Multiplatform app for Android and iOS. The game rules are not
written again in Kotlin: the Go code of `pkg/` runs inside the app, bound with
gomobile (`core/`).

```
mobile/
├── core/         Go core (package core): JSON API over pkg/rules, pkg/solver, pkg/bot, pkg/match/memstate
├── shared/       KMP module: core access, content registry, database, UI (Compose Multiplatform)
├── androidApp/   Android app: binds the Go core as .aar and bundles the content snapshot
├── iosApp/       iOS app: Xcode project (XcodeGen), hosts the shared UI from Shared.framework
└── buildSrc/     the Go steps of the build (gomobile bind, content snapshot)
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
  `androidApp/build/gomobile/android/schmubble-core.aar` (arm, arm64, x86_64). gomobile
  and gobind are Go tools of the repository (`go tool gomobile`).
- `:androidApp:contentSnapshot` runs `tools/content_snapshot` and bundles its
  output as `assets/content`: the same manifest and files the server serves
  under `/api/v1/content`.

Both rerun only when their Go sources or assets change.

## iOS

Needs a Mac with Xcode, Go, a JDK 17+ (`JAVA_HOME` set, also for Xcode) and
[XcodeGen](https://github.com/yonaskolb/XcodeGen) (`brew install xcodegen`).

```bash
make mobile-ios        # or: cd mobile/iosApp && xcodegen; then open iosApp.xcodeproj
make mobile-ios-test   # the shared tests in the simulator
```

`project.yml` is the source of the Xcode project, `iosApp.xcodeproj` and
`Info.plist` are generated and not committed. A build phase runs
`./gradlew :shared:embedAndSignAppleFrameworkForXcode :shared:contentSnapshot`:

- `:shared:goCoreIos` binds `mobile/core` with gomobile to
  `shared/build/gomobile/ios/SchmubbleCore.xcframework` (device and simulator).
  Kotlin calls it through cinterop (`shared/src/nativeInterop/cinterop`).
- `Shared.framework` is dynamic and links the Go core in, so Xcode only
  embeds this one framework.
- `:shared:contentSnapshot` writes the content snapshot, a second build phase
  copies it into the app bundle as `content/`.

The platform parts live in `shared/src/iosMain`: `GoNativeCore` (the Go
core), `KeychainSecretStore` (the session token in the keychain, this device
only), the SQLite driver and the Darwin engine of Ktor, and
`MainViewController`, which builds the `AppGraph` and is hosted by
`iosApp/AppDelegate.swift`. The app talks to the server of the build setting
`SCHMUBBLE_SERVER_URL`, for the backend of `make backend` in the simulator
`http://localhost:8080` (plain HTTP is only allowed to the local network).

## CI and releases

- `.github/workflows/mobile.yml` tests the shared code and builds the debug
  APK on every change of `mobile/`, `pkg/`, `assets/` and the content
  snapshot. Its iOS job runs the shared tests in the simulator and builds the
  app for the simulator (unsigned) once the repository variable
  `MOBILE_IOS_ENABLED` is `true`. iOS releases (signing, TestFlight) are not
  set up yet.
- `.github/workflows/mobile-release.yml` builds the signed APK and app bundle.
  A tag `mobile-v<version>` (for example `mobile-v0.2.0`) makes a GitHub
  release with both; a manual run keeps them as artifacts. The version name
  comes from the tag, the version code counts up with every run.
- Notifications need `androidApp/google-services.json`, which git ignores. The
  release workflow writes it from the repository secret
  `GOOGLE_SERVICES_JSON_BASE64`, see "Notifications" in [docs/development.md](../docs/development.md).
- Signing needs the repository secrets `ANDROID_KEYSTORE_BASE64`,
  `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS` and `ANDROID_KEY_PASSWORD`.
  An upload key is made once with
  `keytool -genkeypair -keystore upload.jks -alias upload -keyalg RSA -keysize 4096 -validity 10000`
  and stored as `base64 -w0 upload.jks`. Keep the keystore safe: the Play
  Store only takes updates signed with it.
- Locally, `./gradlew :androidApp:assembleRelease` builds an unsigned
  release; with `SCHMUBBLE_KEYSTORE_FILE`, `SCHMUBBLE_KEYSTORE_PASSWORD`,
  `SCHMUBBLE_KEY_ALIAS` and `SCHMUBBLE_KEY_PASSWORD` set it signs, like the
  workflow does.

## How the pieces fit

- **GameCore** (`shared/.../core`): typed Kotlin access to the Go core.
  `NativeCore` mirrors the gomobile binding (JSON strings), each platform
  implements it (`GoNativeCore` on Android and iOS). Game states are kept as the
  exact JSON the core wrote (`GameState.json`), so no field gets lost.
- **ContentRegistry** (`shared/.../content`): installs the bundled snapshot
  on the first start, syncs with `GET /api/v1/content/manifest` (ETag) and
  downloads only changed files. Every file is checked against its content
  id before it becomes active. Replaced dictionaries stay installed while
  something refers to them (`collectGarbage`), because games keep the
  dictionary they started with.
- **Languages / Levels**: load the active (or a replaced but still installed)
  dictionary into the core by id, and read the levels of a language.
- **Campaign** (`game/Campaign.kt`): the single player levels, playable
  offline. Every valid move is stored as an attempt with a random id, the
  position id and the dictionary id (the outbox for `POST /levels/sync`),
  and in the local best of the level: the higher score, of equal scores the
  earlier move. Android 8 ships SQLite 3.18, so the queries avoid UPSERT.
- **OfflineGames** (`game/OfflineGames.kt`): games of the player against
  one to three bots of the roster (`assets/bots`, seasonal bots only in
  their season), stored with the core's state JSON. A game keeps the
  dictionary it started with.
- **Account** (`account/Account.kt`): login and registration with
  `POST /auth/token(/register)`. The session token is encrypted with a key
  of the Android keystore (`KeystoreSecretStore`), on iOS it is in the keychain; the user and the server
  are settings in the database. Everything offline works without an account.
  The login through the provider of the server runs in the browser, which
  returns with a link (`sowiemark.us.schmubble:/sso`) to `AppGraph.openLink`.
- **LevelSync** (`game/LevelSync.kt`): pushes the unsynced attempts
  (`POST /levels/sync`, 100 per request), then pulls the best moves changed
  since the last cursor (`GET /levels/scores`) and merges them by maximum,
  of equal scores the earlier move. Rejected attempts keep their local best.
  The progress belongs to one account: progress played without an account
  becomes the account's at the first login, another account starts empty,
  logging out forgets it (after a last sync, or the player confirms).
- **Syncer** (`sync/Syncer.kt`): one sync at a time, content first and then
  the levels while logged in. It runs on start, after every level move and
  on demand; offline it just reports so. A 401 ends the session.
- **OnlineGames** (`online/OnlineGames.kt`): games on the server against
  friends and bots (`/games`). The server judges every move; the draft is
  scored locally with the dictionary of the game (`dictionaryId` of the
  game) while it is installed, through `POST /games/{id}/preview` otherwise.
- **Realtime** (`online/Realtime.kt`): the websocket `/api/v1/ws` with the
  bearer token, open while a screen listens and reconnecting with a growing
  pause. Events only say what changed, the screens refetch; after every
  (re)connect they refetch everything.
- **Friends and profiles** (`api/Social.kt`, `ui/screens/SocialScreens.kt`):
  friend search and requests (live over the websocket), profiles with stats
  and skins, and the ranking of a level among friends.
  Avatars and skin images load with Coil through the Ktor client.
- **Settings** (`ui/model/SettingsModels.kt`, `ui/model/PushModels.kt`,
  `ui/screens/SettingsScreens.kt`): what the server said last stays in the
  database (`account/SettingsCache.kt`). Without a connection the settings of
  the account show that and are locked, until the websocket is back. Language
  and theme belong to the device and always work; the account learns the
  language with the next connection.
- **Texts** (`ui/i18n`): German and English, worded like the website. Every
  language implements the `Texts` interface, so a missing text does not
  compile. The language follows the system unless the player picks one in
  the settings, which also becomes the language of the account.
- **AppGraph.prepareContent** installs the bundled content and deletes
  replaced files that neither running games nor unsynced attempts need.

## Screens

- Home: account card with the state of the sync.
- Account: log in, register, server, sync now, log out.
- Campaign: levels per language with medals → Level: board, rack, live
  preview, medals.
- Play online: games and invitations, updated live → New online game
  (language, friends and bots, board) → Game (waiting room, board, rack,
  preview, history).
- Play against bots offline → New game (language, opponents, board) → Game
  (bots move by themselves).
- Friends: search, requests, friends → Profile (stats, relation; the own one
  with skins).
- Settings: a row for every group → Account (name, password, login provider,
  devices, delete account), Appearance (language, theme), Notifications,
  App & sync (sync now, diagnostics).
- Diagnostics: installed content, content sync, solver and bot game runs on
  the device.

The app talks to `https://schmubble.sowiemark.us` unless `schmubble.serverUrl`
is set in `local.properties`, for example `http://10.0.2.2:8080` for the
backend of `make backend` on the emulator. The
account screen can change the server while logged out.

The diagnostics screen stays English, it is a tool for development.
