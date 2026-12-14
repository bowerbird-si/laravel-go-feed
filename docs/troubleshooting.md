# Troubleshooting

Diagnose protocol validation errors when rendering RSS 2.0, Atom 1.0, and JSON Feed 1.1 documents.

Match errors with `errors.Is` against the exported sentinel variables. Errors that point to a specific field (`ErrMissingField`, `ErrInvalidURL`, `ErrInvalidAtomID`) wrap a `*feed.FieldError` so you can also inspect `fe.Field` with `errors.As`.

| Error | Cause | Fix |
| --- | --- | --- |
| `feed.ErrMissingField` | A required field (`feed.title`, `feed.link`, `feed.description` in RSS, `item.id`, `item.title`, `item.link`, `author.name`, `enclosure.mime_type`) was empty or contained only whitespace or non-XML characters. | Populate the required field with visible text. |
| `feed.ErrMissingTimestamp` | Atom 1.0 requires `<updated>` on `<feed>` and every `<entry>`. An empty feed had no `Updated`, or an entry lacked both `Updated` and `Published`. | Call `WithUpdated` on the feed (for empty feeds) and `WithPublished` or `WithUpdated` on every item. |
| `feed.ErrMissingAuthor` | Atom 1.0 requires a feed-level author unless every entry defines its own author. | Add at least one `Author` on the feed with `WithAuthor`, or add an author on every `Item`. |
| `feed.ErrInvalidAtomID` | Atom 1.0 `<id>` values must be absolute IRIs (such as `https://example.com/post/1`, `file:///path/to/item`, or `tag:example.com,2026:1`). | Pass a full `https://` URL or `tag:` / `urn:` IRI as the item `ID` or feed `WithID`. |
| `feed.ErrDuplicateItemID` | Two items in a JSON Feed shared an identical `ID` (Atom 1.0 permits repeated entry IDs for revisions per RFC 4287). | Assign each `Item` a unique persistent identifier when rendering JSON Feed. |
| `feed.ErrInvalidItemID` | An item `ID` contained invalid UTF-8 bytes (in RSS or JSON Feed) or control/non-XML characters that would be stripped when serializing RSS `<guid>`. | Use valid XML 1.0 UTF-8 characters for every item identifier. |
| `feed.ErrInvalidMIMEType` | An enclosure `MIMEType` was not a valid RFC 9110 `type/subtype` media type (such as `audio/mpeg`). | Pass a full RFC 9110 media type with both type and subtype, and no whitespace around parameter `=`. |
| `feed.ErrInvalidLanguage` | `Feed.Language` contained a value that is not a valid RFC 5646 BCP 47 language tag (such as `en_US`). | Use hyphen-separated BCP 47 tags such as `en` or `en-US`, or call `WithoutLanguage()` to omit it. |
| `feed.ErrInvalidURL` | A feed link, self URL, icon, author URL, item link, enclosure URL, or permalink RSS GUID was not a valid `http://` or `https://` URL. | Use absolute `http://` or `https://` URLs with valid authority, path, query, and at most one `#` fragment. |
| `feed.ErrInvalidTimestamp` | `TimestampFromUnix`, `TimestampFromYMDHMS`, or `TimestampFromTime` received an out-of-range year (outside `1970-9999`) or invalid calendar date/time. | Supply a valid UTC date/time between 1970 and 9999. |
| `feed.ErrInvalidEmail` | `Author.Email` failed the basic ASCII dot-atom and domain subset check (quoted local parts and domain literals are not accepted). | Supply a plain ASCII `local@domain` address or leave `Email` empty to use `<dc:creator>` in RSS. |
| `feed.ErrInvalidFormat` | `Feed.Render` received an unrecognized `Format` value. | Pass `feed.FormatRSS`, `feed.FormatAtom`, or `feed.FormatJSON`. |
| `laravelfeed.ErrInvalidCacheControl` | `ResponseWithCacheControl` received a blank value or invalid HTTP header characters (such as CR/LF or non-ASCII bytes). | Provide a non-blank ASCII `Cache-Control` directive such as `public, max-age=300`. |
