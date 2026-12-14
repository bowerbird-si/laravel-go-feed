package feed

import (
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

var grandfatheredLanguageTags = []string{
	"en-GB-oed",
	"i-ami",
	"i-bnn",
	"i-default",
	"i-enochian",
	"i-hak",
	"i-klingon",
	"i-lux",
	"i-mingo",
	"i-navajo",
	"i-pwn",
	"i-tao",
	"i-tay",
	"i-tsu",
	"sgn-BE-FR",
	"sgn-BE-NL",
	"sgn-CH-DE",
	"art-lojban",
	"cel-gaulish",
	"no-bok",
	"no-nyn",
	"zh-guoyu",
	"zh-hakka",
	"zh-min",
	"zh-min-nan",
	"zh-xiang",
}

func validateFeed(f *Feed) error {
	if f == nil {
		return fieldError(ErrMissingField, "feed.title")
	}
	if err := requireText("feed.title", f.Title); err != nil {
		return err
	}
	if err := requireText("feed.link", f.Link); err != nil {
		return err
	}
	if err := validateURL("feed.link", f.Link); err != nil {
		return err
	}
	if f.SelfURL != "" {
		if err := validateURL("feed.self_url", f.SelfURL); err != nil {
			return err
		}
	}
	if f.Icon != "" {
		if err := validateURL("feed.icon", f.Icon); err != nil {
			return err
		}
	}
	if f.Language != "" && !validLanguageTag(f.Language) {
		return ErrInvalidLanguage
	}
	for _, author := range f.Authors {
		if err := validateAuthor(author); err != nil {
			return err
		}
	}
	for _, item := range f.Items {
		if err := requireText("item.id", item.ID); err != nil {
			return err
		}
		if err := requireText("item.title", item.Title); err != nil {
			return err
		}
		if err := requireText("item.link", item.Link); err != nil {
			return err
		}
		if err := validateURL("item.link", item.Link); err != nil {
			return err
		}
		for _, author := range item.Authors {
			if err := validateAuthor(author); err != nil {
				return err
			}
		}
		for _, enc := range item.Enclosures {
			if err := validateURL("enclosure.url", enc.URL); err != nil {
				return err
			}
			if err := requireText("enclosure.mime_type", enc.MIMEType); err != nil {
				return err
			}
			if !validMIMEType(enc.MIMEType) {
				return ErrInvalidMIMEType
			}
		}
	}
	return nil
}

func requireText(field, value string) error {
	if hasText(value) {
		return nil
	}
	return fieldError(ErrMissingField, field)
}

func hasText(value string) bool {
	for i := 0; i < len(value); {
		r, size := utf8.DecodeRuneInString(value[i:])
		if r == utf8.RuneError && size == 1 {
			i++
			continue
		}
		i += size
		if xmlCharacter(r) && !unicode.IsSpace(r) {
			return true
		}
	}
	return false
}

func xmlCharacter(r rune) bool {
	return r == '\t' || r == '\n' || r == '\r' ||
		(r >= 0x20 && r <= 0xD7FF) ||
		(r >= 0xE000 && r <= 0xFFFD) ||
		(r >= 0x10000 && r <= 0x10FFFF)
}

func validateRSSGUID(value string) error {
	if !utf8.ValidString(value) {
		return ErrInvalidItemID
	}
	for _, r := range value {
		if !xmlCharacter(r) {
			return ErrInvalidItemID
		}
	}
	return nil
}

func validateURL(field, value string) error {
	if !utf8.ValidString(value) {
		return fieldError(ErrInvalidURL, field)
	}
	scheme, rest, ok := strings.Cut(value, "://")
	if !ok || !isHTTPScheme(scheme) {
		return fieldError(ErrInvalidURL, field)
	}
	if validAuthorityAndTail(rest, false) {
		return nil
	}
	return fieldError(ErrInvalidURL, field)
}

func validateAtomID(field, value string) error {
	if !utf8.ValidString(value) {
		return fieldError(ErrInvalidAtomID, field)
	}
	scheme, rest, ok := strings.Cut(value, ":")
	if !ok {
		return fieldError(ErrInvalidAtomID, field)
	}
	if isHTTPScheme(scheme) {
		if err := validateURL(field, value); err != nil {
			return fieldError(ErrInvalidAtomID, field)
		}
		return nil
	}

	if !validNonHTTPScheme(scheme) || rest == "" {
		return fieldError(ErrInvalidAtomID, field)
	}

	var validBody bool
	if afterSlashes, hasSlashes := strings.CutPrefix(rest, "//"); hasSlashes {
		validBody = validAuthorityAndTail(afterSlashes, true)
	} else {
		validBody = validPathQueryFragment(rest)
	}
	if validBody {
		return nil
	}
	return fieldError(ErrInvalidAtomID, field)
}

func validNonHTTPScheme(scheme string) bool {
	if len(scheme) == 0 || !isASCIIAlpha(scheme[0]) {
		return false
	}
	for i := 0; i < len(scheme); i++ {
		b := scheme[i]
		if !isASCIIAlnum(b) && b != '+' && b != '-' && b != '.' {
			return false
		}
	}
	if equalFoldASCII(scheme, "javascript") || equalFoldASCII(scheme, "data") {
		return false
	}
	return true
}

func validAuthorityAndTail(rest string, allowEmptyAuthority bool) bool {
	splitAt := strings.IndexAny(rest, "/?#")
	var authority, tail string
	if splitAt == -1 {
		authority = rest
	} else {
		authority = rest[:splitAt]
		tail = rest[splitAt:]
	}

	var authorityOK bool
	if authority == "" {
		authorityOK = allowEmptyAuthority && tail != ""
	} else {
		authorityOK = iriCharacters(authority, true) && validAuthority(authority)
	}
	return authorityOK && validPathQueryFragment(tail)
}

func validPathQueryFragment(tail string) bool {
	beforeFrag, frag, hasFrag := strings.Cut(tail, "#")
	if hasFrag {
		if strings.ContainsRune(frag, '#') || !iriCharacters(frag, false) {
			return false
		}
	}
	path, query, hasQuery := strings.Cut(beforeFrag, "?")
	if !iriCharacters(path, false) {
		return false
	}
	if hasQuery && !iriCharacters(query, false) {
		return false
	}
	return true
}

func isHTTPScheme(scheme string) bool {
	return equalFoldASCII(scheme, "http") || equalFoldASCII(scheme, "https")
}

func iriCharacters(value string, allowBrackets bool) bool {
	if !utf8.ValidString(value) {
		return false
	}
	for _, r := range value {
		if !xmlCharacter(r) || unicode.IsSpace(r) || unicode.IsControl(r) {
			return false
		}
		switch r {
		case '<', '>', '"', '\\', '^', '{', '}', '|':
			return false
		case '[', ']':
			if !allowBrackets {
				return false
			}
		}
		if r >= 0x80 && !isIRIUCSChar(r) {
			return false
		}
	}
	for i := 0; i < len(value); i++ {
		if value[i] == '%' {
			if i+2 >= len(value) || !isASCIIHex(value[i+1]) || !isASCIIHex(value[i+2]) {
				return false
			}
		}
	}
	return true
}

func isIRIUCSChar(r rune) bool {
	switch {
	case r >= 0xA0 && r <= 0xD7FF,
		r >= 0xF900 && r <= 0xFDCF,
		r >= 0xFDF0 && r <= 0xFFEF,
		r >= 0x10000 && r <= 0x1FFFD,
		r >= 0x20000 && r <= 0x2FFFD,
		r >= 0x30000 && r <= 0x3FFFD,
		r >= 0x40000 && r <= 0x4FFFD,
		r >= 0x50000 && r <= 0x5FFFD,
		r >= 0x60000 && r <= 0x6FFFD,
		r >= 0x70000 && r <= 0x7FFFD,
		r >= 0x80000 && r <= 0x8FFFD,
		r >= 0x90000 && r <= 0x9FFFD,
		r >= 0xA0000 && r <= 0xAFFFD,
		r >= 0xB0000 && r <= 0xBFFFD,
		r >= 0xC0000 && r <= 0xCFFFD,
		r >= 0xD0000 && r <= 0xDFFFD,
		r >= 0xE1000 && r <= 0xEFFFD:
		return true
	default:
		return false
	}
}

func validMIMEType(value string) bool {
	if !utf8.ValidString(value) {
		return false
	}
	slash := strings.IndexByte(value, '/')
	if slash < 0 || !isHTTPToken(value[:slash]) {
		return false
	}
	pos := slash + 1
	subtypeStart := pos
	for pos < len(value) && isHTTPTChar(value[pos]) {
		pos++
	}
	if pos == subtypeStart {
		return false
	}

	for pos < len(value) {
		for pos < len(value) && (value[pos] == ' ' || value[pos] == '\t') {
			pos++
		}
		if pos >= len(value) || value[pos] != ';' {
			return false
		}
		pos++
		for pos < len(value) && (value[pos] == ' ' || value[pos] == '\t') {
			pos++
		}
		nameStart := pos
		for pos < len(value) && isHTTPTChar(value[pos]) {
			pos++
		}
		if pos == nameStart || pos >= len(value) || value[pos] != '=' {
			return false
		}
		pos++
		if pos >= len(value) {
			return false
		}
		if value[pos] == '"' {
			pos++
			closed := false
			for pos < len(value) {
				b := value[pos]
				if b == '\\' {
					pos++
					if pos >= len(value) || !isQuotedPairByte(value[pos]) {
						return false
					}
					pos++
				} else if b == '"' {
					pos++
					closed = true
					break
				} else if isQDTextByte(b) {
					pos++
				} else {
					return false
				}
			}
			if !closed {
				return false
			}
		} else {
			valStart := pos
			for pos < len(value) && isHTTPTChar(value[pos]) {
				pos++
			}
			if pos == valStart {
				return false
			}
		}
	}
	return true
}

func isHTTPTChar(b byte) bool {
	if isASCIIAlnum(b) {
		return true
	}
	return strings.IndexByte("!#$%&'*+-.^_`|~", b) >= 0
}

func isQDTextByte(b byte) bool {
	return b == '\t' || b == ' ' || b == 0x21 ||
		(b >= 0x23 && b <= 0x5B) ||
		(b >= 0x5D && b <= 0x7E) ||
		b >= 0x80
}

func isQuotedPairByte(b byte) bool {
	return b == '\t' || b == ' ' || (b >= 0x21 && b <= 0x7E) || b >= 0x80
}

func isHTTPToken(value string) bool {
	if value == "" {
		return false
	}
	for i := 0; i < len(value); i++ {
		if !isHTTPTChar(value[i]) {
			return false
		}
	}
	return true
}

func validLanguageTag(value string) bool {
	if value == "" || !utf8.ValidString(value) {
		return false
	}
	for _, tag := range grandfatheredLanguageTags {
		if equalFoldASCII(tag, value) {
			return true
		}
	}

	parts := strings.Split(value, "-")
	for _, p := range parts {
		if p == "" {
			return false
		}
	}

	if equalFoldASCII(parts[0], "x") {
		if len(parts) < 2 {
			return false
		}
		for _, p := range parts[1:] {
			if len(p) < 1 || len(p) > 8 || !allASCIIAlnum(p) {
				return false
			}
		}
		return true
	}

	lang := parts[0]
	if !allASCIIAlpha(lang) || len(lang) < 2 || len(lang) > 8 {
		return false
	}
	i := 1

	if len(lang) <= 3 {
		extlangs := 0
		for i < len(parts) && extlangs < 3 && len(parts[i]) == 3 && allASCIIAlpha(parts[i]) {
			i++
			extlangs++
		}
	}

	if i < len(parts) && len(parts[i]) == 4 && allASCIIAlpha(parts[i]) {
		i++
	}

	if i < len(parts) && ((len(parts[i]) == 2 && allASCIIAlpha(parts[i])) || (len(parts[i]) == 3 && allASCIIDigit(parts[i]))) {
		i++
	}

	var seenVariants []string
	for i < len(parts) {
		p := parts[i]
		isVariant := (len(p) >= 5 && len(p) <= 8 && allASCIIAlnum(p)) ||
			(len(p) == 4 && isASCIIDigit(p[0]) && allASCIIAlnum(p))
		if !isVariant {
			break
		}
		lower := strings.ToLower(p)
		if slices.Contains(seenVariants, lower) {
			return false
		}
		seenVariants = append(seenVariants, lower)
		i++
	}

	var seenSingletons []byte
	for i < len(parts) && len(parts[i]) == 1 {
		singleton := toASCIILower(parts[i][0])
		if singleton == 'x' {
			break
		}
		if !isASCIIAlnum(singleton) || slices.Contains(seenSingletons, singleton) {
			return false
		}
		seenSingletons = append(seenSingletons, singleton)
		i++
		extCount := 0
		for i < len(parts) && len(parts[i]) >= 2 && len(parts[i]) <= 8 && allASCIIAlnum(parts[i]) {
			i++
			extCount++
		}
		if extCount == 0 {
			return false
		}
	}

	if i < len(parts) && equalFoldASCII(parts[i], "x") {
		i++
		privCount := 0
		for i < len(parts) && len(parts[i]) >= 1 && len(parts[i]) <= 8 && allASCIIAlnum(parts[i]) {
			i++
			privCount++
		}
		if privCount == 0 {
			return false
		}
	}

	return i == len(parts)
}

func validAuthority(authority string) bool {
	hostPort := authority
	if userinfo, afterAt, hasAt := strings.Cut(authority, "@"); hasAt {
		if strings.ContainsAny(userinfo, "[]") {
			return false
		}
		hostPort = afterAt
	}

	if ipv6Rest, isBracketed := strings.CutPrefix(hostPort, "["); isBracketed {
		addr, portPart, ok := strings.Cut(ipv6Rest, "]")
		if !ok {
			return false
		}
		ip, err := netip.ParseAddr(addr)
		if err != nil || !ip.Is6() || ip.Zone() != "" {
			return false
		}
		if portPart == "" {
			return true
		}
		port, hasColon := strings.CutPrefix(portPart, ":")
		return hasColon && validPort(port)
	}

	host, port, hasColon := strings.Cut(hostPort, ":")
	if !domainName(host, true) {
		return false
	}
	if hasColon {
		return validPort(port)
	}
	return true
}

func validPort(port string) bool {
	if port == "" || !allASCIIDigit(port) {
		return false
	}
	_, err := strconv.ParseUint(port, 10, 16)
	return err == nil
}

func validateAuthor(author Author) error {
	if err := requireText("author.name", author.Name); err != nil {
		return err
	}
	if author.URL != "" {
		if err := validateURL("author.url", author.URL); err != nil {
			return err
		}
	}
	if author.Email != "" && !validEmail(author.Email) {
		return ErrInvalidEmail
	}
	return nil
}

func validEmail(email string) bool {
	local, domain, ok := strings.Cut(email, "@")
	if !ok {
		return false
	}
	for _, part := range strings.Split(local, ".") {
		if part == "" {
			return false
		}
		for i := 0; i < len(part); i++ {
			b := part[i]
			if !isASCIIAlnum(b) && strings.IndexByte("!#$%&'*+-/=?^_{}|~`", b) < 0 {
				return false
			}
		}
	}
	return domainName(domain, false)
}

func domainName(host string, allowIRI bool) bool {
	if allowIRI {
		host = strings.TrimSuffix(host, ".")
	}
	if host == "" {
		return false
	}
	for _, label := range strings.Split(host, ".") {
		if label == "" || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return false
		}
		for _, r := range label {
			if (r < 0x80 && isASCIIAlnum(byte(r))) || r == '-' {
				continue
			}
			if allowIRI && (r == '_' || (r >= 0x80 && (unicode.IsLetter(r) || unicode.IsNumber(r)))) {
				continue
			}
			return false
		}
	}
	return true
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isASCIIDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func isASCIIAlnum(b byte) bool {
	return isASCIIAlpha(b) || isASCIIDigit(b)
}

func isASCIIHex(b byte) bool {
	return isASCIIDigit(b) || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}

func allASCIIAlpha(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isASCIIAlpha(s[i]) {
			return false
		}
	}
	return true
}

func allASCIIDigit(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isASCIIDigit(s[i]) {
			return false
		}
	}
	return true
}

func allASCIIAlnum(s string) bool {
	for i := 0; i < len(s); i++ {
		if !isASCIIAlnum(s[i]) {
			return false
		}
	}
	return true
}

func toASCIILower(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

func equalFoldASCII(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if toASCIILower(a[i]) != toASCIILower(b[i]) {
			return false
		}
	}
	return true
}
