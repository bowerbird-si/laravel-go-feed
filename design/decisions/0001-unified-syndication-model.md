# 0001. Unified feed model with stdlib core and Laravel adapter

Date: 2026-12-14

## Context

`laravel-go-feed` is the Go twin of `laravel-rust-feed` v0.1.0. Applications need RSS 2.0, Atom 1.0, and JSON Feed 1.1 output from one data model, and Laravel for Go v0.3.0 pulls in `go.laravel.com/pagination` which does not build on 32-bit `GOARCH=386`.

## Decision

- Keep the root package `feed` free of third-party and framework imports (Go standard library only), representing syndication data once with `Feed`, `Item`, `Author`, `Enclosure`, and `Timestamp`, and validating format-specific constraints during `Render*`.
- Provide Laravel for Go `*web.Response` helpers in the `laravelfeed` subpackage.
- Report validation errors via `errors.Is` sentinel errors wrapped in `*FieldError` when a specific field failed.

## Consequences

- Callers outside Laravel (CLI tools, static site generators, `net/http` services) import only `github.com/bowerbird-si/laravel-go-feed` with zero transitive dependencies and full 32-bit support.
- Output matches `laravel-rust-feed` v0.1.0 byte-for-byte, verified by golden tests in `testdata/golden/`.
