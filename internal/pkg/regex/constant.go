package regex

const (
	ONLY_ALPHABETICAL                 = `^[A-Za-z]+$`
	NO_WHITESPACE_AND_SYMBOL          = `^[A-Za-z0-9]*$`
	ONLY_ALPHANUMERICS                = `^[A-Za-z0-9]+$`
	ONLY_ALPHANUMERICS_AND_WHITESPACE = `^[A-Za-z0-9 ]+$`
	ONLY_ALPHANUMERICS_AND_DASH       = `^[A-Za-z0-9-]+$`
	PHONE_PATTERN                     = `^\+?[0-9\-\(\)]*$`
)
