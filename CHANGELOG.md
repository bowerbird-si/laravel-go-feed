# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.1.0] - 2026-12-14

### Added

- Framework-free `feed` package (`github.com/bowerbird-si/laravel-go-feed`) building and rendering RSS 2.0, Atom 1.0 (RFC 4287), and JSON Feed 1.1 documents from a single typed model (`Feed`, `Item`, `Author`, `Enclosure`, `Timestamp`, `Format`).
- Strict validation for `http(s)` URLs, absolute Atom IRIs (including `file:///`), `type/subtype` media types with strict parameters, BCP 47 language tag syntax, basic ASCII emails, XML-safe RSS GUIDs, unique valid-UTF-8 JSON Feed item IDs, UTC timestamps (`1970-9999`), and XML/HTML escaping.
- Five golden fixtures matching `bowerbird-si/laravel-rust-feed` v0.1.0 byte-for-byte.
- `laravelfeed` subpackage (`github.com/bowerbird-si/laravel-go-feed/laravelfeed`) for Laravel for Go v0.3.0 `*web.Response` helpers (`Response`, `ResponseWithCacheControl`, `RSSResponse`, `AtomResponse`, `JSONResponse`).
- Package documentation (`docs/index.md`, `getting-started.md`, `cookbook.md`, `troubleshooting.md`, `differences-from-rust.md`, `home.toml`).
