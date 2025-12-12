package validation

import (
	"regexp"
	"strings"
)

var (
	// Email regex pattern (RFC 5322 simplified)
	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
)

// ValidateEmail validates email format
func ValidateEmail(email string) bool {
	if email == "" {
		return false
	}

	// Check length
	if len(email) > 254 { // RFC 5321 limit
		return false
	}

	// Check format
	if !emailRegex.MatchString(email) {
		return false
	}

	// Additional checks
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return false
	}

	localPart := parts[0]
	domain := parts[1]

	// Local part checks
	if len(localPart) == 0 || len(localPart) > 64 {
		return false
	}

	// Domain checks
	if len(domain) == 0 || len(domain) > 253 {
		return false
	}

	// Domain must have at least one dot
	if !strings.Contains(domain, ".") {
		return false
	}

	return true
}

// ValidatePassword validates password strength
func ValidatePassword(password string) (bool, string) {
	if password == "" {
		return false, "password is required"
	}

	if len(password) < 8 {
		return false, "password must be at least 8 characters long"
	}

	if len(password) > 128 {
		return false, "password must be no more than 128 characters long"
	}

	return true, ""
}

