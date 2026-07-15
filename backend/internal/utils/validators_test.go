package utils

import (
	"testing"
)

func TestValidatePhoneNumber(t *testing.T) {
	tests := []struct {
		phone string
		want  bool
	}{
		{"9876543210", true},   // Valid Indian mobile starting with 9
		{"8765432109", true},   // Valid starting with 8
		{"7654321098", true},   // Valid starting with 7
		{"6543210987", true},   // Valid starting with 6
		{"+919876543210", true}, // Valid prefix
		{"919876543210", true},  // Valid prefix
		{"5432109876", false},  // Invalid starting digit
		{"987654321", false},   // Too short (9 digits)
		{"98765432101", false},  // Too long (11 digits)
		{"abc9876543", false},   // Non-numeric characters
		{"", false},            // Empty string
	}

	for _, tt := range tests {
		t.Run(tt.phone, func(t *testing.T) {
			got := ValidatePhoneNumber(tt.phone)
			if got != tt.want {
				t.Errorf("ValidatePhoneNumber(%q) = %v; want %v", tt.phone, got, tt.want)
			}
		})
	}
}

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		email string
		want  bool
	}{
		{"user@example.com", true},
		{"user.name+alias@domain.co.in", true},
		{"user@domain", false},          // Missing TLD
		{"@domain.com", false},          // Missing username
		{"user@.com", false},            // Missing domain name
		{"user @domain.com", false},     // Spaces not allowed
		{"", false},                     // Empty string
	}

	for _, tt := range tests {
		t.Run(tt.email, func(t *testing.T) {
			got := ValidateEmail(tt.email)
			if got != tt.want {
				t.Errorf("ValidateEmail(%q) = %v; want %v", tt.email, got, tt.want)
			}
		})
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		want     bool
	}{
		{"Valid password", "Secure123!", true},
		{"Too short", "Sec1!", false},
		{"No uppercase", "secure123!", false},
		{"No lowercase", "SECURE123!", false},
		{"No digits", "SecurePass!", false},
		{"No special characters", "Secure1234", false},
		{"Empty password", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ValidatePassword(tt.password)
			if got != tt.want {
				t.Errorf("ValidatePassword() for %q = %v; want %v", tt.name, got, tt.want)
			}
		})
	}
}
