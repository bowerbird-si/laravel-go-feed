# Differences from the Rust package

`laravel-go-feed` mirrors [`laravel-rust-feed`](https://oss.bowerbird.si/feed/) v0.1.0 and produces identical RSS 2.0, Atom 1.0, and JSON Feed 1.1 output, with idiomatic Go adjustments documented below.

## Package layout instead of Cargo features

In Rust, `laravel-rust-feed` gates HTTP response helpers behind the default `laravel` Cargo feature. In Go, the module splits cleanly into two packages:

- `github.com/bowerbird-si/laravel-go-feed` (`package feed`): framework-free core with zero external dependencies, compatible with `GOARCH=386`.
- `github.com/bowerbird-si/laravel-go-feed/laravelfeed` (`package laravelfeed`): Laravel for Go v0.3.0 `*web.Response` helpers (`Response`, `ResponseWithCacheControl`, `RSSResponse`, `AtomResponse`, `JSONResponse`).

## Sentinel errors and `FieldError`

Rust uses a single `#[non_exhaustive]` `FeedError` enum. Go exposes `errors.Is` sentinel errors (`feed.ErrMissingField`, `feed.ErrInvalidURL`, `feed.ErrInvalidAtomID`, and so on) and wraps field-specific failures in `*feed.FieldError` (inspectable with `errors.As`).

Because Go `Format` is a defined `string` type rather than a closed enum, `Feed.Render` also returns `feed.ErrInvalidFormat` for unrecognized format values, and `Format.ContentType()` returns `""`.

HTTP `Cache-Control` validation lives in the adapter as `laravelfeed.ErrInvalidCacheControl`.

## Optional fields use Go zero values

Rust distinguishes `None` from `Some("")` using `Option<String>`. In Go, optional string fields (`Feed.ID`, `Feed.SelfURL`, `Feed.Language`, `Feed.Icon`, `Feed.Copyright`, `Author.Email`, `Author.URL`, `Item.Summary`, `Item.ContentHTML`, `Item.ContentText`) treat the empty string `""` as unset and omit the corresponding XML or JSON field.

- `feed.New` sets `Language` to `"en"`. Call `f.WithoutLanguage()` (or set `f.Language = ""`) to omit the language tag; setting a non-empty invalid value such as `" "` or `"en_US"` returns `feed.ErrInvalidLanguage`.
- Optional timestamps (`Feed.Updated`, `Item.Published`, `Item.Updated`) use `*feed.Timestamp` pointers where `nil` means absent.

## Standard `time.Time` conversion

In addition to `TimestampFromUnix` and `TimestampFromYMDHMS`, Go provides `feed.TimestampFromTime(time.Time)` (converting to UTC at second precision within `1970-9999`) and `(Timestamp).Time() time.Time`.

## Pointer builder and `Clone`

`feed.New` returns `*feed.Feed` whose `With*` and `AddItem` methods mutate the receiver and return it for chaining, combining Rust's `add_item` and `push_item`. Use `f.Clone()` when deriving per-format copies (for example, changing `SelfURL` per route) from one shared feed.

## Invalid UTF-8 bytes

Rust `String` values are always valid UTF-8. Go strings can contain arbitrary bytes, so `laravel-go-feed` rejects invalid UTF-8 in validated URLs, Atom IDs, RSS GUIDs, MIME types, and language tags, and strips invalid UTF-8 bytes alongside illegal XML 1.0 characters during XML escaping.

## Wire output parity

Golden tests in [`testdata/golden/`](../testdata/golden) verify that RSS 2.0, Atom 1.0, and JSON Feed 1.1 documents rendered by `laravel-go-feed` match `laravel-rust-feed` v0.1.0 byte-for-byte.
