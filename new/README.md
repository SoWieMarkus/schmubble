# schmubble (new)

Rebuild of the schmubble backend and website. The game engine stays in `../pkg`, the embedded languages, avatars and skins in `../assets`. Everything here lives in the root Go module, so `new/` imports both directly.

## Layout

```
new/
├── cmd/schmubble/        main.go: API annotations for swag, calls app.Run
├── api/openapi/          generated OpenAPI spec (swag), served at /api/docs
└── internal/
    ├── app/              config, wiring, router, health checks, background jobs, shutdown
    ├── auth/             accounts, argon2id passwords, server side sessions, RequireUser
    ├── user/             public profiles, user search, profile changes
    ├── friend/           friend requests and friendships
    ├── meta/             languages (letters, scores, flags) and avatars
    ├── domain/           business errors with stable codes, mapped to HTTP status codes
    └── platform/
        ├── store/        SQLite: goose migrations, SQL queries, sqlc generated code, transactions
        ├── httpx/        JSON decoding and validation, problem+json errors
        └── metrics/      Prometheus metrics
```

## Development

Run everything from `new/`:

```bash
make backend    # API on :8080, metrics on :9091, data in ./.data
make test       # tests of new/ and pkg/
make generate   # after changing SQL or handler annotations
```

Configuration comes from environment variables, see `.env.example`.

## API

- Base path `/api/v1`, docs at `/api/docs/index.html`.
- Auth is an HttpOnly session cookie from `POST /auth/login` or `POST /auth/register`.
- State changing requests must come from `PUBLIC_URL` (cross origin protection).
- Errors are RFC 9457 problem details. The `code` field is stable, and the website translates it.
