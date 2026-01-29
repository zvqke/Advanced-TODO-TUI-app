package main

import (
	"time"
)

// User represents a registered user
type User struct {
	ID       int
	Username string
	// Email field removed
	PasswordHash string
	CreatedAt    time.Time
	LastLogin    time.Time
	Verified     bool
}

// Session represents an active user session
type Session struct {
	SessionID    string
	UserID       int
	Username     string
	LoginTime    time.Time
	LastActivity time.Time
	ExpiresAt    time.Time
}

// CAPTCHAChallenge represents a CAPTCHA question
type CAPTCHAChallenge struct {
	ID       string
	Question string
	Answer   string
	Type     string // "math", "text", "logic"
	Options  []string
	Attempts int
}

// AuthState tracks authentication state
type AuthState struct {
	CurrentUser    *User
	CurrentSession *Session
	IsLoggedIn     bool
	AuthMode       string // "login", "register", "captcha"
	UsernameInput  string
	// EmailInput field removed
	PasswordInput   string
	PasswordConfirm string
	CAPTCHAInput    string
	CurrentCAPTCHA  *CAPTCHAChallenge
	ErrorMessage    string
	SuccessMessage  string
	CAPTCHAAttempts int
	FocusedField    string
}

// AuthMode constants
const (
	AuthModeLogin    = "login"
	AuthModeRegister = "register"
	AuthModeCAPTCHA  = "captcha"
	AuthModeMain     = "main"
)
