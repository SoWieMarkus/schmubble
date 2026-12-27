# Development

## Layout

```
├── pkg/                  game engine: board, tiles, rules (match), solver, single player levels
├── assets/               embedded content: languages/<code> (rules, dictionary, levels), cosmetics, bots, events
├── tools/                board builder, dictionary generator, level generator, solver example
├── cmd/schmubble/        main.go: API annotations for swag, calls app.Run
├── api/openapi/          generated OpenAPI spec (swag), served at /api/docs
├── internal/
│   ├── app/              config, wiring, router, health checks, background jobs, shutdown
│   ├── auth/             accounts, argon2id passwords, login through an OpenID Connect provider, server side sessions (cookie or bearer token), RequireUser
│   ├── user/             public profiles, user search, profile changes
│   ├── friend/           friend requests and friendships
│   ├── game/             games, invitations, moves, previews; adapters to the pkg/match rules
│   ├── bot/              bot worker: picks moves with pkg/solver at three levels
│   ├── level/            single player levels: serves assets/languages/<code>/levels.json, checks moves, keeps best scores, syncs offline attempts
│   ├── daily/            daily challenges from DAILY_DIR: best scores, reveal the day after, streaks, event rewards
│   ├── content/          content manifest and files apps keep offline (dictionaries, letters, levels, bots), by content id
│   ├── realtime/         websocket hub: presence, friend and game events
│   ├── push/             notifications while the app is closed: Firebase Cloud Messaging (Android) and Web Push (browsers)
│   ├── meta/             languages (letters, scores, flags) and avatars
│   ├── domain/           business errors with stable codes, mapped to HTTP status codes
│   └── platform/
│       ├── store/        SQLite: goose migrations, SQL queries, sqlc generated code, transactions
│       ├── httpx/        JSON decoding and validation, problem+json errors
│       └── metrics/      Prometheus metrics
├── mobile/               Kotlin Multiplatform app (Android), with its Go core in mobile/core (gomobile), see mobile/README.md
├── website/              React 19, Vite, Tailwind 4, TanStack Query, react-router, i18next (de, en), three.js
├── deploy/               Dockerfiles for the backend (context: repository root) and the website (nginx)
├── dev/                  Docker Compose stack: app, Prometheus, Grafana
└── monitoring/           Prometheus config, alert rules, Grafana dashboard
```

## Development

Run everything from the repository root:

```bash
make up         # whole stack in Docker: app :3000, Grafana :3001 (admin/admin), Prometheus :9090
make down       # stop it, data volumes stay
make install    # website dependencies
make backend    # API on :8080, metrics on :9091, data in ./.data
make website    # website on :5173, proxies /api (and the websocket) to the backend
make test       # Go tests (including pkg/) and the website tests
make generate   # after changing SQL or handler annotations, also refreshes the website API types
```

Configuration comes from environment variables, see `.env.example`.

## API

- Base path `/api/v1`, docs at `/api/docs/index.html`.
- Auth is an HttpOnly session cookie from `POST /auth/login` or `POST /auth/register`.
- State changing requests must come from `PUBLIC_URL` (cross origin protection).
- Errors are RFC 9457 problem details. The `code` field is stable, and the website translates it.
- `GET /ws` is a websocket of JSON events `{type, data}`: `presence`, `friend.request`, `friend.accepted` and `game.invited|updated|started|move|finished|abandoned`. Events only say what changed, the client refetches over HTTP. `presence` goes to friends and to the players of shared waiting or running games; the game page patches the `online` flag of players with it.

## Login provider

- `OIDC_ISSUER`, `OIDC_CLIENT_ID` and `OIDC_CLIENT_SECRET` turn on the login through an OpenID Connect provider, `OIDC_NAME` is its name on the button. The provider needs the redirect URL `PUBLIC_URL/api/v1/auth/sso/callback`.
- Unknown users get an account without a password. An existing account with the same username is never taken over, its owner links it in the settings of the website or the app.
- Accounts without a password confirm sensitive changes (first password, deleting the account) with a login from the last 10 minutes.
- `PASSWORD_REGISTRATION_ENABLED=false` only allows new accounts from the provider, `PASSWORD_LOGIN_ENABLED=false` also turns off existing passwords. Accounts that are not linked by then are locked out.
- The mobile app opens `GET /auth/sso/app` in the browser, which returns to the app on `sowiemark.us.schmubble:/sso` with a code. The app redeems it with `POST /auth/token/sso`, or links the account it is logged into with `POST /account/sso/app`, see `internal/auth/sso_app.go`.
- To try it, run `go run ./cmd/dev-idp` in [gokit](https://github.com/SoWieMarkus/gokit), a provider that accepts every username, and start the backend with `OIDC_ISSUER=http://localhost:9000 OIDC_CLIENT_ID=schmubble OIDC_CLIENT_SECRET=dev`. An Android emulator reaches both after `adb reverse tcp:5173 tcp:5173` and `adb reverse tcp:9000 tcp:9000`, with `http://localhost:5173` as the server in the app. Start the website with `npm run dev -- --host 127.0.0.1` for that, adb does not reach it on IPv6.

## Games

- A game has 2 to 4 seats: the creator, invited friends and bots (`easy`, `medium`, `hard`). It starts once every invitation is answered. With fewer than two players left it is abandoned.
- The board is chosen from the presets in `pkg/board/boards` (`GET /boards`, `board` on `POST /games`, the classic board when empty). Each game stores its layout, so later changes to a preset leave running games alone.
- The board decides the mode of a game (`match.ModeOf`): `blitz` is short with half a bag, `marathon` long with two bags, every other board is classic. XP for finishing and winning scale with the mode, and the best game of a profile only counts classic games. `board.GamePresets()` lists the boards of games, `board.Presets()` those of levels and daily challenges, which have blitz but no marathon.
- The rules run in `pkg/match`. The game package stores state in the pkg encodings: board layout, bag and racks, and moves as payload strings. Tiles on the board are replayed from the place moves.
- `POST /games/{id}/preview` checks and scores a placement without playing it. Invalid placements answer `200` with `valid: false` and a code such as `not_connected` or `invalid_word`.
- Forfeiting works at any time, every other move only on your turn.
- Bots think outside of transactions and play with an optimistic version check. Games waiting for a bot are resumed when the server starts.

## Levels

- Single player puzzles: a board with a few words on it and a rack of 7 tiles. The player makes one move, its score earns a medal: bronze, silver, gold or champion (the best possible move).
- Levels are generated offline by `tools/level_generator` (see [docs/tools/level_generator.md](tools/level_generator.md)) and embedded from `assets/languages/<language>/levels.json`. The medal thresholds come from the scores of every legal move of the position.
- `GET /levels/{language}` lists them with the player's best move, `GET /levels/{language}/{number}` returns board, tiles and rack, `POST .../preview` scores a move without recording it and `POST .../attempts` plays it. Levels can be replayed, the best move per player and level is kept in `level_scores`.

## Daily challenges

- One single player position per UTC day and language, played like a level but without medals. While the day runs, players see the score of their moves and nothing else. They can play as often as they like, and the best move is kept.
- The day after, `GET /daily/{language}/{date}` reveals the best possible move, the player's rank and percentile among everyone, and `.../friends` the ranking among friends with the words they played and where. Before that it answers `daily_not_revealed`, so nobody can copy a friend.
- Playing either language keeps the streak, shown on profiles. One missed day per ISO week (Monday to Sunday) is forgiven.
- Challenges are generated with `tools/level_generator -daily` and read from `DAILY_DIR` (a volume, `dev/daily` holds an example), see [docs/tools/level_generator.md](tools/level_generator.md). Events (`assets/events/events.json`) title their days ("Advent #1") and can reward an exclusive skin, which is hidden from players who do not own it.

## Notifications

- Players who are not online are notified when it is their turn in a game with another person, when a friend invites them to a game, and at a time they choose (19:00 by default) when they have not played the daily challenge. All of it is set in the settings of the app and the website, and each device turns them on for itself.
- "Online" means an open websocket. The app closes it in the background, the website 15 seconds after its tab was hidden.
- `internal/push` runs them as jobs every 30 seconds. A turn or an invitation has to wait for a minute first, `games.turn_notified_at` and `game_players.invite_notified` make sure it is reported once. A reminder comes at most an hour late, and once per UTC day.
- A device is subscribed with its session (`PUT /push/subscription`), logging out ends its notifications. Devices the push service reports as gone are deleted.
- Browsers need no setup. The server creates its keys in `DATA_DIR/vapid.json` at the first start; keep the file, without it every browser has to subscribe again. Browsers only allow notifications on https and localhost, iPhones only after adding the website to the home screen.
- The Android app needs a Firebase project with an Android app `sowiemark.us.schmubble`:
  - `google-services.json` goes to `mobile/androidApp/`. Git ignores it, the release workflow writes it from the repository secret `GOOGLE_SERVICES_JSON_BASE64`. Builds without it do not offer notifications.
  - The key of a service account (Project settings, Service accounts) is secret. It stays on the server, `FCM_CREDENTIALS_FILE` is its path. It must be readable for user 65532 in the image.
- iOS has no notifications yet, the app does not show their settings.

## Website

- `src/api`: fetch client, generated types (`schema.gen.ts`), TanStack Query hooks and the websocket client (`realtime.ts`), which invalidates queries and shows toasts.
- `src/i18n`: `en.ts` defines every text, `de.ts` must match it (enforced by the type). API error codes translate via `errors.<code>`.
- `src/components/Tile.tsx`: `Tile` and `TileBack`. `TileBack` takes a `skin` prop: the default skin draws the theme colour, every other skin an image from `assets/cosmetics/skins`.
- Dialogs are bottom sheets on phones (vaul) and centered dialogs on larger screens (Radix).
- `src/game`: the game page parts. `geometry.ts` maps board units to cells, `usePanZoom` handles pinch, pan, wheel and double tap, `useTileDrag` drags tiles with pointer events (tiles float above the finger on touch), `draft.ts` keeps the move being built in localStorage, `usePreview` asks the server for legality and score while tiles move.
- `src/three`: `Tile3D` is the 3D tile (wooden body, letter texture, skin on the back). It powers the rain after a won game and the turnable tile on the own profile, which previews the selected skin. three.js loads lazily, and without WebGL or with reduced motion the pages fall back to flat tiles.

## Operations

- `deploy/backend.Dockerfile` builds from the repository root (`go.mod`, `pkg/`, `assets/`, `cmd/`, `api/` and `internal/`), `backend.Dockerfile.dockerignore` keeps the context small. The image is distroless and stores the database in `/data`.
- `deploy/website.Dockerfile` serves the build with nginx and proxies `/api/` and the websocket (`/api/v1/ws`, long timeouts, upgrade headers) to `BACKEND_URL`.
- Metrics are served on `:9091/metrics`: HTTP, logins, friend requests, games, moves, bot thinking time, websocket connections and events, push notifications, Go runtime and database pool. `monitoring/alerts.yml` alerts on a down backend, 5xx rate, slow requests, slow bots and dropped live events.

## Tools

Run them from their own folder, they work relative to it:

```bash
cd tools/board_builder && go run .         # web editor for custom boards on :8080
cd tools/dictionary_generator && go run .  # compiles assets/languages/*/words.txt into binary DAWG dictionaries
cd tools/level_generator && go run .       # appends single player levels to assets/languages/<language>/levels.json
cd tools/solver_example && go run .        # prints the best moves for a sample rack
```
