# watertight

A small Go backend, from HTTP to Postgres, that shows where the walls between layers go and makes the compiler and the linter hold them up. The app is a todo list with users.

```
cmd/watertight/
├── main.go
└── api/
    ├── app/                 one surface: requests, responses, its own tokens
    └── internal/response/   the only place that writes an answer
internal/
├── services/<name>/         one file per method: its params, result and errors
│   ├── internal/rules/      business rules as pure functions
│   └── internal/store/      the SQL, one file per entity
└── calotepay/               a pretend payment gateway that takes its time
```

## The walls

| Rule | Held by |
| --- | --- |
| Only a service reads its own store | the compiler, through `internal/` |
| A service never hands out a store type | `scripts/lint-store-leak.sh` |
| A table belongs to one service, and no other names it | `scripts/lint-tables.sh` |
| A rule is pure: no database, no context, no clock | `depguard`, with a short list of allowed imports |
| A store only runs SQL and never asks a rule | the same, with its own list |
| A service gets its clock from its constructor | `forbidigo` bans `time.Now` in services |
| Every error a method can return is handled | sealed errors and `gochecksumtype`, where `default` doesn't count |
| Every answer has the same shape | `forbidigo`, outside `response` |

Each layer knows only the one below it and has its own types, even when two look alike. The upper layer converts.

## Running it

Needs Go 1.27, Postgres 18, [goose](https://github.com/pressly/goose) for the migrations and golangci-lint 2 for the lint.

```sh
goose -dir internal/db/migrations postgres "$DATABASE_URL" up
DATABASE_URL=... APP_JWT_SECRET=... go run ./cmd/watertight   # 127.0.0.1:18090
make lint
make test
```
