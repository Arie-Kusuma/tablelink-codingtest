package sanitizer

import (
	"strings"
	"unicode"

	"golang.org/x/net/idna"
	"golang.org/x/text/unicode/norm"
)

func SanitizeEmail(input string) string {
	// Normalize unicode (important to avoid homoglyph attacks)
	email := norm.NFKC.String(input)

	// Trim whitespace including unicode
	email = strings.TrimFunc(email, func(r rune) bool {
		return unicode.IsSpace(r)
	})

	// Strip surrounding quotes if user input like `"email@x.com"`
	email = strings.Trim(email, `"'`)

	// Remove dangerous control characters (CR, LF, NULL, etc)
	email = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 { // ASCII control chars
			return -1
		}
		return r
	}, email)

	// Remove zero-width characters (common phishing trick)
	email = strings.Map(func(r rune) rune {
		switch r {
		case '\u200B', '\u200C', '\u200D', '\uFEFF':
			return -1
		}
		return r
	}, email)

	// Lowercase whole email (safe for most systems)
	email = strings.ToLower(email)

	// Split local@domain — sanitize domain with IDN rules
	parts := strings.Split(email, "@")
	if len(parts) == 2 {
		local := parts[0]
		domain := parts[1]

		// Convert unicode domain → punycode (production recommended)
		asciiDomain, err := idna.Lookup.ToASCII(domain)
		if err == nil {
			domain = asciiDomain
		}

		return local + "@" + domain
	}

	// In case input doesn't contain '@', still return sanitized string
	return email
}
