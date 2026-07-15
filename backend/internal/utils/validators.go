package utils

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	// Indian mobile numbers: 10 digits, starting with 6-9
	indianPhoneRegex = regexp.MustCompile(`^[6-9]\d{9}$`)
	// Basic email regex
	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
)

// ValidatePhoneNumber checks if the string is a valid 10-digit Indian phone number
func ValidatePhoneNumber(phone string) bool {
	// Remove any country prefix (like +91 or 91) if present, for strict 10-digit validation
	phone = strings.TrimPrefix(phone, "+91")
	phone = strings.TrimPrefix(phone, "91")
	phone = strings.TrimSpace(phone)
	return indianPhoneRegex.MatchString(phone)
}

// NormalizePhoneNumber normalizes phone number to standard 10 digit representation
func NormalizePhoneNumber(phone string) string {
	phone = strings.TrimPrefix(phone, "+91")
	phone = strings.TrimPrefix(phone, "91")
	return strings.TrimSpace(phone)
}

// ValidateEmail checks if the email matches a standard format
func ValidateEmail(email string) bool {
	return emailRegex.MatchString(email)
}

// ValidatePassword checks password rules:
// - At least 8 characters
// - At least one uppercase letter
// - At least one lowercase letter
// - At least one number
// - At least one special character
func ValidatePassword(password string) bool {
	if len(password) < 8 {
		return false
	}

	var (
		hasUpper   bool
		hasLower   bool
		hasNumber  bool
		hasSpecial bool
	)

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	return hasUpper && hasLower && hasNumber && hasSpecial
}
