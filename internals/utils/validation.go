package utils

import (
	"errors"
	"regexp"
)

var emailRegex = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

func ValidateEmail(email string) error {
	if email == "" {
		return errors.New("email is required")
	}

	if !emailRegex.MatchString(email) {
		return errors.New("invalid email address")
	}

	return nil
}

func ValidatePassword(password string) error {
	var (
		upperRegex   = regexp.MustCompile(`[A-Z]`)
		lowerRegex   = regexp.MustCompile(`[a-z]`)
		numberRegex  = regexp.MustCompile(`[0-9]`)
		specialRegex = regexp.MustCompile(`[!@#$%^&*(),.?":{}|<>]`)
	)
	if password == "" {
		return errors.New("password is required")
	}

	// Minimum 8 characters
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters long")
	}

	hasUpper := upperRegex.MatchString(password)
	hasLower := lowerRegex.MatchString(password)
	hasNumber := numberRegex.MatchString(password)
	hasSpecial :=specialRegex.MatchString(password)

	if !hasUpper {
		return errors.New("password must contain at least one uppercase letter")
	}

	if !hasLower {
		return errors.New("password must contain at least one lowercase letter")
	}

	if !hasNumber {
		return errors.New("password must contain at least one number")
	}

	if !hasSpecial {
		return errors.New("password must contain at least one special character")
	}

	return nil
}