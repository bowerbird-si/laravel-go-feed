# Differences from the Rust package

`laravel-go-feed` mirrors [`laravel-rust-feed`](https://oss.bowerbird.si/feed/) v0.1.0 with idiomatic Go types, error handling, and package layout. Five committed golden fixtures match the Rust twin byte-for-byte; intentional Go differences and shared validator limits are listed below.

## Package layout instead of Cargo features

In Rust, `laravel-rust-feed` gates HTTP response helpers behind the default `laravel` Cargo feature. In Go, the module splits cleanly into two packages:

- `github.com/bowerbird-si/laravel-go-feed` (`package feed`): framework-free core with zero external dependencies, compatible with `GOARCH=386`.
- `github.com/bowerbird-si/laravel-go-feed/laravelfeed` (`package laravelfeed`): Laravel for Go v0.3.0 `*web.Response` helpers (`Response`, `ResponseWithCacheControl`, `RSSResponse`, `AtomResponse`, `JSONResponse`).

## Sentinel errors and `FieldError`

Rust uses a single `#[non_exhaustive]` `FeedError` enum. Go exposes `errors.Is` sentinel errors (`feed.ErrMissingField`, `feed.ErrInvalidURL`, `feed.ErrInvalidAtomID`, and so on) and wraps field-specific failures in `*feed.FieldError` (inspectable with `errors.As`).

Because Go `Format` is a defined `string` type rather than a closed enum, `Feed.Render` returns `feed.ErrInvalidFormat` for unrecognized format values, and `Format.ContentType()` returns `""`.

HTTP `Cache-Control` syntax validation lives in the adapter as `laravelfeed.ErrInvalidCacheControl`. It checks for a non-blank ASCII HTTP header value without CR/LF or control bytes; callers supply valid cache directive semantics.

## Optional fields and zero values

Rust distinguishes `None` from `Some("")` using `Option<String>`. In Go, optional string fields (`Feed.ID`, `Feed.SelfURL`, `Feed.Language`, `Feed.Icon`, `Feed.Copyright`, `Author.Email`, `Author.URL`, `Item.Summary`, `Item.ContentHTML`, `Item.ContentText`) treat the empty string `""` as unset and omit the corresponding XML or JSON field.

- `feed.New` sets `Language` to `"en"`. Call `f.WithoutLanguage()` (or set `f.Language = ""`) to omit the language tag; setting a non-empty invalid value such as `" "` or `"en_US"` returns `feed.ErrInvalidLanguage`.
- Optional timestamps (`Feed.Updated`, `Item.Published`, `Item.Updated`) use `*feed.Timestamp` pointers where `nil` means absent.
- The zero value `feed.Timestamp{}` represents the Unix epoch (`1970-01-01T00:00:00Z`).

## Standard `time.Time` conversion

In addition to `TimestampFromUnix` and `TimestampFromYMDHMS`, Go provides `feed.TimestampFromTime(time.Time)` (converting to UTC at second precision within `1970-9999`) and `(Timestamp).Time() time.Time`.

## Pointer builder, ownership, and `Clone`

`feed.New` returns `*feed.Feed` whose `With*` and `AddItem` methods mutate the receiver and return it for chaining, combining Rust's `add_item` and `push_item`. Mutating builder methods require a non-nil `*Feed`; calling `Render*` on a `nil` `*Feed` returns a `*FieldError` wrapping `feed.ErrMissingField`.

`AddItem` copies the `Item` value while sharing its nested slices and timestamp pointers with the caller unless cloned. Use `f.Clone()` when deriving independent per-format copies (for example, setting a different `SelfURL` per route) from one shared feed.

## JSON escaping and invalid UTF-8 bytes

Rust `String` values are always valid UTF-8, and `serde_json` emits U+2028 (LINE SEPARATOR) and U+2029 (PARAGRAPH SEPARATOR) literally.

- Go's `encoding/json` escapes U+2028 and U+2029 as `\u2028` and `\u2029` even with `SetEscapeHTML(false)`.
- Go strings can contain arbitrary bytes. `laravel-go-feed` rejects invalid UTF-8 in validated URLs, Atom IDs, RSS GUIDs, JSON Feed item IDs (`ErrInvalidItemID`), MIME types, and language tags. During XML serialization, invalid UTF-8 bytes in free-text fields are stripped alongside illegal XML 1.0 characters. During JSON Feed serialization, Go's `encoding/json` replaces invalid UTF-8 bytes in non-ID text fields with U+FFFD.

## Shared validator scope and golden parity

Both twins enforce the same practical validator subsets rather than full external registries:

- Language tags check RFC 5646 syntax (including grandfathered tags and duplicate variant/singleton checks) without consulting the IANA subtag registry.
- Enclosure MIME types require `type/subtype` and strict `name=value` parameters (rejecting empty trailing `;` parameters).
- URL and Atom IRI checks use a restricted RFC 3987 character subset (for example, rejecting private-use characters in query strings).

Golden tests in [`testdata/golden/`](../testdata/golden) verify that the five RSS 2.0, Atom 1.0, and JSON Feed 1.1 golden fixtures match `laravel-rust-feed` v0.1.0 byte-for-byte.
