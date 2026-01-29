package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// HashPassword hashes a password using bcrypt
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// VerifyPassword checks if a password matches its hash
func VerifyPassword(hash, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateSessionID creates a random session ID
func GenerateSessionID() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// CreateSession creates a new session for a user
func CreateSession(user *User) *Session {
	return &Session{
		SessionID:    GenerateSessionID(),
		UserID:       user.ID,
		Username:     user.Username,
		LoginTime:    time.Now(),
		LastActivity: time.Now(),
		ExpiresAt:    time.Now().Add(24 * time.Hour), // 24 hour session
	}
}

// IsSessionValid checks if a session is still valid
func IsSessionValid(session *Session) bool {
	return session != nil && time.Now().Before(session.ExpiresAt)
}

// Advanced CAPTCHA Generation

// GenerateMathCAPTCHA creates a math problem CAPTCHA
func GenerateMathCAPTCHA() *CAPTCHAChallenge {
	num1, _ := rand.Int(rand.Reader, big.NewInt(100))
	num2, _ := rand.Int(rand.Reader, big.NewInt(100))
	op, _ := rand.Int(rand.Reader, big.NewInt(3))

	var question string
	var answer string

	switch op.Int64() {
	case 0: // Addition
		n1, n2 := num1.Int64()+1, num2.Int64()+1
		question = fmt.Sprintf("What is %d + %d?", n1, n2)
		answer = fmt.Sprintf("%d", n1+n2)
	case 1: // Subtraction
		n1, n2 := num1.Int64()+50, num2.Int64()+1
		if n1 < n2 {
			n1, n2 = n2, n1
		}
		question = fmt.Sprintf("What is %d - %d?", n1, n2)
		answer = fmt.Sprintf("%d", n1-n2)
	case 2: // Multiplication
		n1, n2 := num1.Int64()%20+1, num2.Int64()%20+1
		question = fmt.Sprintf("What is %d × %d?", n1, n2)
		answer = fmt.Sprintf("%d", n1*n2)
	}

	return &CAPTCHAChallenge{
		ID:       GenerateSessionID()[:16],
		Question: question,
		Answer:   answer,
		Type:     "math",
		Attempts: 0,
	}
}

// GenerateLogicCAPTCHA creates a logic puzzle CAPTCHA
func GenerateLogicCAPTCHA() *CAPTCHAChallenge {
	puzzles := []map[string]string{
		{
			"question": "If all roses are flowers and some flowers fade quickly, can we say all roses fade quickly?",
			"answer":   "no",
		},
		{
			"question": "A farmer has 17 sheep. All but 9 ran away. How many are left?",
			"answer":   "9",
		},
		{
			"question": "What comes next in the sequence: 2, 4, 8, 16, ?",
			"answer":   "32",
		},
		{
			"question": "If you have a bowl with 6 apples and you take away 3, how many do you have in your hand?",
			"answer":   "3",
		},
		{
			"question": "What has keys but no locks?",
			"answer":   "piano",
		},
	}

	idx, _ := rand.Int(rand.Reader, big.NewInt(int64(len(puzzles))))
	puzzle := puzzles[idx.Int64()]

	return &CAPTCHAChallenge{
		ID:       GenerateSessionID()[:16],
		Question: puzzle["question"],
		Answer:   strings.ToLower(puzzle["answer"]),
		Type:     "logic",
		Attempts: 0,
	}
}

// GenerateSequenceCAPTCHA creates a sequence recognition CAPTCHA
func GenerateSequenceCAPTCHA() *CAPTCHAChallenge {
	sequences := []map[string]string{
		{
			"question": "Complete: A, B, C, D, ?",
			"answer":   "e",
		},
		{
			"question": "Complete: 1, 1, 2, 3, 5, 8, ?",
			"answer":   "13",
		},
		{
			"question": "Complete: Z, Y, X, W, ?",
			"answer":   "v",
		},
		{
			"question": "Complete: 2, 4, 6, 8, ?",
			"answer":   "10",
		},
		{
			"question": "Complete: 5, 10, 15, 20, ?",
			"answer":   "25",
		},
	}

	idx, _ := rand.Int(rand.Reader, big.NewInt(int64(len(sequences))))
	seq := sequences[idx.Int64()]

	return &CAPTCHAChallenge{
		ID:       GenerateSessionID()[:16],
		Question: seq["question"],
		Answer:   strings.ToLower(seq["answer"]),
		Type:     "sequence",
		Attempts: 0,
	}
}

// GenerateRandomCAPTCHA picks a random CAPTCHA type
func GenerateRandomCAPTCHA() *CAPTCHAChallenge {
	captchaTypes, _ := rand.Int(rand.Reader, big.NewInt(3))

	switch captchaTypes.Int64() {
	case 0:
		return GenerateMathCAPTCHA()
	case 1:
		return GenerateLogicCAPTCHA()
	case 2:
		return GenerateSequenceCAPTCHA()
	default:
		return GenerateMathCAPTCHA()
	}
}

// VerifyCAPTCHA checks if the answer is correct
func VerifyCAPTCHA(captcha *CAPTCHAChallenge, userAnswer string) bool {
	// Make comparison case-insensitive and trim whitespace
	userAnswer = strings.TrimSpace(strings.ToLower(userAnswer))
	return userAnswer == strings.ToLower(captcha.Answer)
}

// ValidateUsername checks if username is valid
func ValidateUsername(username string) error {
	if len(username) < 3 {
		return fmt.Errorf("username must be at least 3 characters")
	}
	if len(username) > 20 {
		return fmt.Errorf("username must be 20 characters or less")
	}
	// Allow alphanumeric and underscore
	for _, ch := range username {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_') {
			return fmt.Errorf("username can only contain letters, numbers, and underscore")
		}
	}
	return nil
}

// ValidatePassword checks if password is strong
func ValidatePassword(password string) error {
	if len(password) < 6 {
		return fmt.Errorf("password must be at least 6 characters")
	}
	if len(password) > 50 {
		return fmt.Errorf("password must be 50 characters or less")
	}

	hasUpper := false
	hasLower := false

	for _, ch := range password {
		if ch >= 'A' && ch <= 'Z' {
			hasUpper = true
		} else if ch >= 'a' && ch <= 'z' {
			hasLower = true
		} else {
			return fmt.Errorf("password can only contain letters (no numbers or symbols)")
		}
	}

	if !hasUpper || !hasLower {
		return fmt.Errorf("password must contain both uppercase and lowercase letters")
	}

	return nil
}

// ValidateEmail checks if email format is valid (basic)
func ValidateEmail(email string) error {
	if len(email) < 5 || len(email) > 100 {
		return fmt.Errorf("invalid email length")
	}
	if !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		return fmt.Errorf("invalid email format")
	}
	parts := strings.Split(email, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return fmt.Errorf("invalid email format")
	}
	return nil
}
