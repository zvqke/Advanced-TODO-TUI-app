package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// LoadUsers loads all users from JSON file
func LoadUsers() ([]User, error) {
	data, err := os.ReadFile(UsersFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []User{}, nil
		}
		return nil, err
	}

	var users []User
	err = json.Unmarshal(data, &users)
	if err != nil {
		return nil, err
	}

	return users, nil
}

const UsersFile = "users.json"
const SessionsFile = "sessions.json"

// SaveUsers saves all users to JSON file
func SaveUsers(users []User) error {
	data, err := json.MarshalIndent(users, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(UsersFile, data, 0644)
}

// SaveSessions saves all sessions to JSON file
func SaveSessions(sessions []Session) error {
	data, err := json.MarshalIndent(sessions, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(SessionsFile, data, 0644)
}

// LoadSessions loads all sessions from JSON file
func LoadSessions() ([]Session, error) {
	data, err := os.ReadFile(SessionsFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []Session{}, nil
		}
		return nil, err
	}

	var sessions []Session
	err = json.Unmarshal(data, &sessions)
	if err != nil {
		return nil, err
	}

	return sessions, nil
}

// GetNextUserID returns the next available user ID
func GetNextUserID(users []User) int {
	maxID := 0
	for _, user := range users {
		if user.ID > maxID {
			maxID = user.ID
		}
	}
	return maxID + 1
}

// FindUserByUsername finds a user by username
func FindUserByUsername(users []User, username string) *User {
	for i, user := range users {
		if user.Username == username {
			return &users[i]
		}
	}
	return nil
}

// FindUserByEmail finds a user by email
// FindUserByEmail removed (no longer needed)

// FindSessionByID finds a session by session ID
func FindSessionByID(sessions []Session, sessionID string) *Session {
	for i, session := range sessions {
		if session.SessionID == sessionID {
			return &sessions[i]
		}
	}
	return nil
}

// RegisterUser creates a new user account
func RegisterUser(users []User, username, password string) (*User, error) {
	// Validate inputs
	if err := ValidateUsername(username); err != nil {
		return nil, err
	}
	if err := ValidatePassword(password); err != nil {
		return nil, err
	}

	// Check if username already exists
	if FindUserByUsername(users, username) != nil {
		return nil, fmt.Errorf("username already taken")
	}

	// Hash password
	hash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	user := User{
		ID:           GetNextUserID(users),
		Username:     username,
		PasswordHash: hash,
		CreatedAt:    now,
		LastLogin:    now,
		Verified:     true,
	}

	return &user, nil
}

// LoginUser authenticates a user
func LoginUser(users []User, username, password string) (*User, error) {
	user := FindUserByUsername(users, username)
	if user == nil {
		return nil, fmt.Errorf("user not found")
	}

	if !VerifyPassword(user.PasswordHash, password) {
		return nil, fmt.Errorf("invalid password")
	}

	return user, nil
}
