package users

import (
	"net/mail"
	"regexp"
	"strings"
	"time"
	_ "time/tzdata" // timezone names also work on Windows and in small containers
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/currency"
)

// Messages that registration and profile changes share.
const (
	displayNameRule = "must be 1 to 100 characters long, without control characters"
	timezoneRule    = "must be a timezone name such as Asia/Jakarta"
)

var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

// NormalizeEmail returns the form in which addresses are stored and compared.
func NormalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// normalize returns a cleaned copy, or a *ValidationError listing every problem.
// Messages never repeat the input, so a password cannot end up in a log.
func (r Registration) normalize() (Registration, error) {
	r.Email = NormalizeEmail(r.Email)
	r.DisplayName = strings.TrimSpace(r.DisplayName)

	var problems []FieldError
	check := func(ok bool, field, message string) {
		if !ok {
			problems = append(problems, FieldError{field, message})
		}
	}
	check(validEmail(r.Email), "email", "must be a valid email address of at most 254 characters")
	// The password is not trimmed: spaces are allowed and count.
	n := utf8.RuneCountInString(r.Password)
	check(n >= 12 && n <= 128, "password", "must be 12 to 128 characters long")
	check(validDisplayName(r.DisplayName), "displayName", displayNameRule)
	check(validCurrency(r.Currency), "currency", "must be an ISO 4217 code such as IDR or USD")
	check(validTimezone(r.Timezone), "timezone", timezoneRule)

	if problems != nil {
		return Registration{}, &ValidationError{problems}
	}
	return r, nil
}

func validEmail(s string) bool {
	if len(s) > 254 || strings.ContainsFunc(s, func(c rune) bool { return c <= ' ' || c > '~' }) {
		return false
	}
	// ParseAddress also accepts "Name <a@b.c>", so compare with the input.
	address, err := mail.ParseAddress(s)
	return err == nil && address.Address == s
}

func validDisplayName(s string) bool {
	n := utf8.RuneCountInString(s)
	return n >= 1 && n <= 100 && !strings.ContainsFunc(s, unicode.IsControl)
}

func validCurrency(s string) bool {
	if !currencyCode.MatchString(s) || s == "XXX" || s == "XTS" { // "none" and "testing"
		return false
	}
	_, err := currency.ParseISO(s)
	return err == nil
}

func validTimezone(s string) bool {
	if s == "" || s == "Local" { // Go accepts these, but they are not real names
		return false
	}
	_, err := time.LoadLocation(s)
	return err == nil
}
