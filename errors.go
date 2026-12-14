package feed

import (
	"errors"
	"fmt"
)

var (
	// ErrMissingField indicates a required field is empty or contains only
	// whitespace or characters stripped by XML serialization.
	ErrMissingField = errors.New("missing required field")

	// ErrInvalidURL indicates a URL field is not an absolute HTTP or HTTPS URL
	// with a valid host and IRI path, query, or fragment.
	ErrInvalidURL = errors.New("invalid HTTP or HTTPS URL")

	// ErrInvalidEmail indicates an author email failed basic ASCII dot-atom and
	// domain validation.
	ErrInvalidEmail = errors.New("invalid author email")

	// ErrInvalidTimestamp indicates a UTC timestamp falls outside 1970-9999 or
	// contains an invalid calendar or clock component.
	ErrInvalidTimestamp = errors.New("invalid UTC timestamp (supported years: 1970-9999)")

	// ErrMissingTimestamp indicates an Atom feed or entry lacks a timestamp for
	// its required update date.
	ErrMissingTimestamp = errors.New("missing update timestamp required by Atom for feed and every entry")

	// ErrMissingAuthor indicates an Atom feed lacks a feed author and either has
	// no entries or has an entry without authors.
	ErrMissingAuthor = errors.New("missing author required by Atom on feed or every entry")

	// ErrInvalidAtomID indicates an Atom identifier is not a valid absolute IRI.
	ErrInvalidAtomID = errors.New("invalid absolute Atom identifier")

	// ErrDuplicateItemID indicates two items share an identifier in a JSON Feed.
	ErrDuplicateItemID = errors.New("JSON Feed item identifiers must be unique")

	// ErrInvalidItemID indicates an item identifier contains invalid UTF-8 bytes
	// or characters that cannot be represented verbatim in RSS XML.
	ErrInvalidItemID = errors.New("item identifier contains invalid UTF-8 or non-XML characters")

	// ErrInvalidMIMEType indicates an enclosure MIME type is not a valid RFC 9110
	// type/subtype media type.
	ErrInvalidMIMEType = errors.New("invalid enclosure MIME type")

	// ErrInvalidLanguage indicates a feed language tag is not a valid RFC 5646
	// BCP 47 language tag.
	ErrInvalidLanguage = errors.New("invalid BCP 47 language tag")

	// ErrInvalidFormat indicates an unsupported Format value was passed to Render.
	ErrInvalidFormat = errors.New("unsupported feed format")
)

// FieldError wraps a sentinel validation error with the name of the offending
// field, such as "feed.link" or "item.id".
type FieldError struct {
	// Err is the underlying sentinel error (for example [ErrMissingField],
	// [ErrInvalidURL], or [ErrInvalidAtomID]).
	Err error
	// Field identifies the invalid field.
	Field string
}

// Error returns a human-readable validation message including the field name.
func (e *FieldError) Error() string {
	switch {
	case errors.Is(e.Err, ErrMissingField):
		return fmt.Sprintf("%s: %s", e.Err.Error(), e.Field)
	case errors.Is(e.Err, ErrInvalidURL), errors.Is(e.Err, ErrInvalidAtomID):
		return fmt.Sprintf("%s in %s", e.Err.Error(), e.Field)
	default:
		return fmt.Sprintf("%s (%s)", e.Err.Error(), e.Field)
	}
}

// Unwrap returns the underlying sentinel error for use with [errors.Is].
func (e *FieldError) Unwrap() error {
	return e.Err
}

func fieldError(sentinel error, field string) error {
	return &FieldError{Err: sentinel, Field: field}
}
