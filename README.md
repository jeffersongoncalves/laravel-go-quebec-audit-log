![Laravel Go Quebec Audit Log](banners/laravel-go-quebec-audit-log.png)

# Laravel Go Quebec Audit Log

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-quebec-audit-log?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-quebec-audit-log/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-quebec-audit-log/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-quebec-audit-log/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-quebec-audit-log?style=flat-square)](LICENSE.md)

Quebec Law 25 makes the enterprise responsible for the personal information it holds (s. 3.1) and requires security measures reasonable for its sensitivity (s. 10). This module keeps an audit trail for [Laravel for Go](https://go.laravel.com): who viewed, changed, deleted or anonymized personal information. Column names only, never values; append-only and hash-chained in the [laravel-go-privacy](https://github.com/jeffersongoncalves/laravel-go-privacy) engine's `privacy_audit_logs`, so `quebec:audit-verify` finds an entry altered, removed from the middle or inserted. The columns are those declared on [laravel-go-quebec](https://github.com/jeffersongoncalves/laravel-go-quebec).

Go port of [jeffersongoncalves/laravel-quebec-audit-log](https://github.com/jeffersongoncalves/laravel-quebec-audit-log).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-quebec-audit-log
```

```go
laravel.Options{
	Packages: []laravel.Package{
		quebec.New(func(cfg *privacy.Config) { cfg.Models = ... }), // the declared personal information
		quebecauditlog.New(),                                      // quebec:audit-verify
	},
}
```

The chain is keyed with `QUEBEC_HASH_KEY` (then `PRIVACY_HASH_KEY`, then `APP_KEY`); rotating the key makes older entries fail verification.

## Usage

Anonymizations (request deletions, retention) are logged by the engine on its own. Log the rest where it happens:

```go
ana := privacy.NewSubject("Customer", customer.ID)

entry, err := quebecauditlog.Viewed(r, ana, "Support ticket #42") // every declared column
entry.Actor = &staff
quebecauditlog.Record(r, entry.Request(r))                        // + IP and user agent
quebecauditlog.Viewed(r, ana, "Billing", "email")                 // or name the columns

if entry, ok, err := quebecauditlog.Updated(r, ana, "email", "updated_at"); ok { // only "email" counts
	quebecauditlog.Record(r, entry)
}
quebecauditlog.Record(r, quebecauditlog.Deleted(ana))
quebecauditlog.Record(r, privacy.Entry{Action: "shared", Subject: &ana, Purpose: "payment processor"})

quebecauditlog.Verify(r) // id of the first broken entry, 0 when intact
```

```bash
your-app quebec:audit-verify
```

The IP address and user agent are personal information, so they stay out of the hash chain and can be anonymized without breaking it.

Errors come back as `error` (undeclared model, no hash key, query errors). Differences from the PHP package: no model trait or observers (call the helpers), and the log lives in the engine's table.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
