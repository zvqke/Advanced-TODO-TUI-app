package main

import (
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	// Initialize authentication system
	err := InitializeAuth()
	if err != nil {
		log.Printf("Error initializing auth: %v", err)
	}

	// Load existing tasks
	tasks, err := LoadTasks()
	if err != nil {
		log.Printf("Error loading tasks: %v", err)
		tasks = []Task{}
	}

	// Initialize todo app state
	todoState := AppState{
		Tasks:            tasks,
		CurrentTaskIndex: 0,
		InputMode:        false,
		InputBuffer:      "",
		FilterStatus:     "",
		SortBy:           "priority",
		ShowStats:        false,
		EditingTaskID:    0,
	}

	// Initialize auth state
	authState := AuthState{
		CurrentUser:    nil,
		CurrentSession: nil,
		IsLoggedIn:     false,
		AuthMode:       AuthModeLogin,
		UsernameInput:  "",
		// EmailInput removed
		PasswordInput:   "",
		PasswordConfirm: "",
		CAPTCHAInput:    "",
		CurrentCAPTCHA:  nil,
		ErrorMessage:    "",
		SuccessMessage:  "",
		CAPTCHAAttempts: 0,
		FocusedField:    "username",
	}

	// Create and run the model
	model := Model{
		State:     todoState,
		AuthState: authState,
	}

	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		log.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
