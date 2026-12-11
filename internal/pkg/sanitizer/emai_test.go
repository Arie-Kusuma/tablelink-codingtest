package sanitizer_test

import (
	. "tablelink/internal/pkg/sanitizer" // replace with your actual package
	"testing"
)

func TestSanitizeEmail(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "trim spaces",
			input:    "   Arie@mail.com   ",
			expected: "arie@mail.com",
		},
		{
			name:     "unicode normalization",
			input:    "a\u0301rie@mail.com", // 'a' + combining acute
			expected: "árie@mail.com",       // precomposed á
		},
		{
			name:     "remove zero-width",
			input:    "ar\u200Bie@mail.com",
			expected: "arie@mail.com",
		},
		{
			name:     "remove quotes",
			input:    `"arie@mail.com"`,
			expected: "arie@mail.com",
		},
		{
			name:     "control chars removed",
			input:    "ar\rie\n@mail.com",
			expected: "arie@mail.com",
		},
		{
			name:     "lowercasing",
			input:    "ARIE@MAIL.COM",
			expected: "arie@mail.com",
		},
		{
			name:     "IDN domain converted to punycode",
			input:    "user@bücher.de",
			expected: "user@xn--bcher-kva.de",
		},
		{
			name:     "no at symbol still sanitizes",
			input:    "   HELLO WORLD   ",
			expected: "hello world",
		},
		{
			name:     "idempotency — sanitized twice yields same result",
			input:    SanitizeEmail(`  ARiE@mail.COM  `),
			expected: "arie@mail.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SanitizeEmail(tt.input)
			if got != tt.expected {
				t.Fatalf("SanitizeEmail(%q) = %q, expected %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestSanitizeEmail_IDNSecurity(t *testing.T) {
	email := "test@пример.рф"
	got := SanitizeEmail(email)
	expected := "test@xn--e1afmkfd.xn--p1ai"

	if got != expected {
		t.Fatalf("punycode mismatch: got %q, expected %q", got, expected)
	}
}

func TestSanitizeEmail_HeaderInjection(t *testing.T) {
	got := SanitizeEmail("hack\r\ninjected@mail.com")
	expected := "hackinjected@mail.com"

	if got != expected {
		t.Fatalf("header injection not sanitized: got %q, expected %q", got, expected)
	}
}
