![Laravel Go Zapier](banners/laravel-go-zapier.png)

# Laravel Go Zapier

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-zapier?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-zapier/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-zapier/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-zapier/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-zapier?style=flat-square)](LICENSE.md)

[Zapier](https://zapier.com) client for [Laravel for Go](https://go.laravel.com): send data to named Catch Hooks, and manage zaps, tasks and the profile through the API.

Go port of [jeffersongoncalves/laravel-zapier](https://github.com/jeffersongoncalves/laravel-zapier).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-zapier
```

```go
import zapier "github.com/jeffersongoncalves/laravel-go-zapier"

laravel.Options{
	Packages: []laravel.Package{zapier.New()},
}
```

| Env | Default | |
|---|---|---|
| `ZAPIER_HOOKS` | | Named Catch Hooks: `new-lead=https://hooks.zapier.com/...;signup=https://...` |
| `ZAPIER_HOOK_NEW_LEAD` | | Shortcut for the `new-lead` hook |
| `ZAPIER_API_KEY` | | Sent as `X-API-Key` on API calls (hooks need none) |
| `ZAPIER_BASE_URL` | `https://api.zapier.com/v1` | API base URL |
| `ZAPIER_TIMEOUT` | `10` | Seconds |

## Usage

```go
z := zapier.From(ctx)

res, err := z.Send(ctx, "new-lead", map[string]any{"email": "ann@acme.com"})
z.Send(ctx, "https://hooks.zapier.com/hooks/catch/9/xyz", payload) // a URL works too
z.HookURL("new-lead")

z.Zaps(ctx)
z.Zap(ctx, "z1")
z.EnableZap(ctx, "z1")
z.DisableZap(ctx, "z1")
z.Tasks(ctx, "z1")
z.Profile(ctx)
```

Errors come back as `error`: `ErrUnknownHook` or `ErrMissingAPIKey` (nothing sent), `*APIError` with Zapier's status and raw body, or the HTTP error. `zapier.WithConfig(cfg)` builds a client without the env; `zapier.ParseHooks` reads the `ZAPIER_HOOKS` format.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
