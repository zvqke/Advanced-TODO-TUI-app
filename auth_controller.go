package main

import (
	"fmt"
	"time"
)

// Global auth state and users list
var AllUsers []User
var AllSessions []Session

// InitializeAuth loads users and sessions from storage
func InitializeAuth() error {
	var err error
	AllUsers, err = LoadUsers()
	if err != nil {
		return err
	}

	AllSessions, err = LoadSessions()
	if err != nil {
		return err
	}

	// Clean up expired sessions
	AllSessions = cleanExpiredSessions(AllSessions)
	SaveSessions(AllSessions)

	return nil
}

// cleanExpiredSessions removes expired sessions
func cleanExpiredSessions(sessions []Session) []Session {
	var valid []Session
	for _, session := range sessions {
		if IsSessionValid(&session) {
			valid = append(valid, session)
		}
	}
	return valid
}

// HandleLogin attempts to log in a user
func HandleLogin(username, password string) (*User, error) {
	if username == "" || password == "" {
		return nil, fmt.Errorf("username and password required")
	}

	user, err := LoginUser(AllUsers, username, password)
	if err != nil {
		return nil, err
	}

	// Update last login time
	for i, u := range AllUsers {
		if u.ID == user.ID {
			AllUsers[i].LastLogin = time.Now()
			break
		}
	}
	SaveUsers(AllUsers)

	return user, nil
}

// HandleRegister creates a new user account
func HandleRegister(username, password, confirmPassword string) (*User, error) {
	if password != confirmPassword {
		return nil, fmt.Errorf("passwords do not match")
	}

	// Username validation is now handled in RegisterUser

	user, err := RegisterUser(AllUsers, username, password)
	if err != nil {
		return nil, err
	}

	// Add to users list
	AllUsers = append(AllUsers, *user)
	SaveUsers(AllUsers)

	return user, nil
}

// CreateUserSession creates and saves a new session
func CreateUserSession(user *User) *Session {
	session := CreateSession(user)
	AllSessions = append(AllSessions, *session)
	SaveSessions(AllSessions)
	return session
}

// ValidateUsername checks if username is available
func ValidateUsernameAvailable(username string) bool {
	return FindUserByUsername(AllUsers, username) == nil
}

// ValidateEmailAvailable checks if email is available
// ValidateEmailAvailable removed (no longer needed)

// UpdateUserLastActivity updates session activity
func UpdateUserLastActivity(session *Session) {
	for i, s := range AllSessions {
		if s.SessionID == session.SessionID {
			AllSessions[i].LastActivity = time.Now()
			SaveSessions(AllSessions)
			break
		}
	}
}
