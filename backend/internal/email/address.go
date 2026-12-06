package email

import (
	"net/mail"
	"strings"
)

func NormalizeSUSTAddress(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func IsSUSTAddress(value string) bool {
	if value == "" || len(value) > 255 {
		return false
	}
	parsed, err := mail.ParseAddress(value)
	if err != nil || parsed.Address != value {
		return false
	}
	at := strings.LastIndexByte(value, '@')
	return at > 0 && value[at+1:] == "student.sust.edu"
}

func IsConfiguredGmailAddress(value, configured string) bool {
	configured = NormalizeSUSTAddress(configured)
	if !IsGmailAddress(configured) {
		return false
	}
	return NormalizeSUSTAddress(value) == configured
}

func IsGmailAddress(value string) bool {
	if value == "" || len(value) > 255 {
		return false
	}
	parsed, err := mail.ParseAddress(value)
	if err != nil || parsed.Address != value {
		return false
	}
	at := strings.LastIndexByte(value, '@')
	return at > 0 && value[at+1:] == "gmail.com"
}
