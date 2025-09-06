package auth

import (
	"book-inventory/models"
	"net/mail"
	"regexp"
	"strings"
)

// Validate username
func ValidateUsername(username string) (bool, string) {
	username = strings.TrimSpace(username)
	if username == "" {
		return false, "Field username required"
	}
	if len(username) < 4 {
		return false, "Username must be at least 4 characters"
	}
	if len(username) > 20 {
		return false, "Username cannot be more than 20 characters"
	}
	return true, ""
}

// Validate email
func ValidateEmail(email string) (bool, string) {
	email = strings.TrimSpace(email)
	if email == "" {
		return false, "Field email required"
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return false, "Invalid email format"
	}
	return true, ""
}

// Validate password
func ValidatePassword(password string) (bool, string) {
	password = strings.TrimSpace(password)
	if password == "" {
		return false, "Field password required"
	}
	if len(password) < 8 {
		return false, "Password must be at least 8 characters long"
	}
	if len(password) > 64 {
		return false, "Password cannot be more than 64 characters long"
	}
	if !regexp.MustCompile(`[A-Z]`).MatchString(password) {
		return false, "Password must contain at least one uppercase letter"
	}
	if !regexp.MustCompile(`[a-z]`).MatchString(password) {
		return false, "Password must contain at least one lowercase letter"
	}
	if !regexp.MustCompile(`[0-9\W]`).MatchString(password) {
		return false, "Password must contain at least one number or symbol"
	}
	return true, ""
}

// Validate register input
func ValidateRegisterInput(user models.User) (bool, []string) {
	var errors []string

	if ok, msg := ValidateUsername(user.Username); !ok {
		errors = append(errors, msg)
	}

	if ok, msg := ValidateEmail(user.Email); !ok {
		errors = append(errors, msg)
	}

	if ok, msg := ValidatePassword(user.Password); !ok {
		errors = append(errors, msg)
	}

	return len(errors) == 0, errors
}

// Validate product
func ValidateBookName(bookName string) (bool, string) {
	bookName = strings.TrimSpace(bookName)
	if bookName == "" {
		return false, "Field title required"
	}
	if len(bookName) < 10 {
		return false, "Title must be at least 10 characters long"
	}
	if len(bookName) > 255 {
		return false, "Title cannot be more than 255 characters long"
	}
	if !regexp.MustCompile(`^[a-zA-Z0-9\s\-_]+$`).MatchString(bookName) {
		return false, "Title can only contain letters, numbers, spaces, hyphens, and underscores"
	}
	return true, ""
}

// Validate author
func ValidateAuthorName(authorName string) (bool, string) {
	authorName = strings.TrimSpace(authorName)

	if authorName == "" {
		return false, "Filed author required"
	}

	if len(authorName) < 3 {
		return false, "Title must be at least 3 characters long"
	}
	if len(authorName) > 50 {
		return false, "Title cannot be more than 50 characters long"
	}

	return true, ""
}

// Validate stock
func ValidateStock(stock int) (bool, string) {
	if stock < 0 {
		return false, "Stock cannot be negative"
	}
	return true, ""
}

// Validate description
func ValidateDescripion(description string) (bool, string) {
	description = strings.TrimSpace(description)
	if description == "" {
		return false, "Filed description required"
	}

	return true, ""
}

func ValidateBookInput(book models.Books) (bool, []string) {
	var errs []string

	if ok, msg := ValidateBookName(book.Title); !ok {
		errs = append(errs, msg)
	}
	if ok, msg := ValidateAuthorName(book.Author); !ok {
		errs = append(errs, msg)
	}
	if ok, msg := ValidateStock(book.Stock); !ok {
		errs = append(errs, msg)
	}
	if ok, msg := ValidateDescripion(book.Description); !ok {
		errs = append(errs, msg)
	}
	return len(errs) == 0, errs
}
