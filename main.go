package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Model struct {
	State     AppState
	AuthState AuthState
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles all user input and updates the state
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle authentication flow first
	if !m.AuthState.IsLoggedIn {
		return m.handleAuthInput(msg)
	}

	// Handle todo app input (only when logged in)
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Handle input mode FIRST - this prevents command keys from being processed while typing
		if m.State.InputMode {
			switch msg.String() {
			case "backspace":
				if len(m.State.InputBuffer) > 0 {
					m.State.InputBuffer = m.State.InputBuffer[:len(m.State.InputBuffer)-1]
				}
				return m, nil
			case "space":
				m.State.InputBuffer += " "
				return m, nil
			case "enter":
				if m.State.InputBuffer == "" {
					// Empty input - cancel
					m.State.InputMode = false
					m.State.EditingTaskID = 0
					m.State.ErrorMessage = ""
					return m, nil
				}

				if m.State.EditingTaskID != 0 {
					// Update existing task
					task := FindTask(m.State.Tasks, m.State.EditingTaskID)
					if task != nil {
						if m.State.EditingField == "duedate" {
							// Parse and update due date
							dueDate, err := ParseDueDate(m.State.InputBuffer)
							if err != nil {
								// Show error and keep input mode active
								m.State.ErrorMessage = "❌ Invalid date format! Use YYYY-MM-DD (e.g., 2026-02-15)"
								m.State.ErrorTimeout = 3 // Show for 3 seconds
								return m, nil
							}
							task.DueDate = dueDate
							m.State.ErrorMessage = ""
						} else {
							// Update title
							task.Title = m.State.InputBuffer
						}
						m.State.Tasks = UpdateTask(m.State.Tasks, m.State.EditingTaskID, *task)
						m.State.EditingTaskID = 0
						m.State.EditingField = ""
					}
				} else if m.State.InputPlaceholder == "Search tasks..." {
					// Update search query
					m.State.SearchQuery = m.State.InputBuffer
					m.State.InputMode = false
					m.State.ErrorMessage = ""
				} else {
					// Create new task
					newTask := CreateTask(m.State.InputBuffer, "General", PriorityMedium)
					newTask.ID = GetNextTaskID(m.State.Tasks)
					m.State.Tasks = append(m.State.Tasks, newTask)
					m.State.ErrorMessage = ""
				}

				m.State.InputMode = false
				m.State.InputBuffer = ""
				SaveTasks(m.State.Tasks)
				return m, nil
			case "esc":
				m.State.InputMode = false
				m.State.InputBuffer = ""
				m.State.EditingTaskID = 0
				return m, nil
			default:
				// Handle regular character input
				if len(msg.Runes) > 0 {
					for _, r := range msg.Runes {
						m.State.InputBuffer += string(r)
					}
				}
				return m, nil
			}
		}

		// Now handle command keys (only when NOT in input mode)
		switch msg.String() {
		case "q", "ctrl+c":
			SaveTasks(m.State.Tasks)
			return m, tea.Quit

		case "n":
			// New task mode
			m.State.InputMode = true
			m.State.InputBuffer = ""
			m.State.InputPlaceholder = "Enter task title..."
			m.State.EditingTaskID = 0
			return m, nil

		case "e":
			// Edit task
			if len(m.State.Tasks) > 0 && m.State.CurrentTaskIndex < len(m.State.Tasks) {
				task := m.State.Tasks[m.State.CurrentTaskIndex]
				m.State.EditingTaskID = task.ID
				m.State.EditingField = "title"
				m.State.InputMode = true
				m.State.InputBuffer = task.Title
				m.State.InputPlaceholder = "Edit task title..."
			}
			return m, nil

		case "d":
			// Delete task
			if len(m.State.Tasks) > 0 && m.State.CurrentTaskIndex < len(m.State.Tasks) {
				taskID := m.State.Tasks[m.State.CurrentTaskIndex].ID
				m.State.Tasks = DeleteTask(m.State.Tasks, taskID)
				if m.State.CurrentTaskIndex >= len(m.State.Tasks) && len(m.State.Tasks) > 0 {
					m.State.CurrentTaskIndex = len(m.State.Tasks) - 1
				}
				SaveTasks(m.State.Tasks)
			}
			return m, nil

		case "u":
			// Edit due date (YYYY-MM-DD format)
			if len(m.State.Tasks) > 0 && m.State.CurrentTaskIndex < len(m.State.Tasks) {
				task := m.State.Tasks[m.State.CurrentTaskIndex]
				m.State.EditingTaskID = task.ID
				m.State.EditingField = "duedate"
				m.State.InputMode = true
				m.State.InputBuffer = ""
				if !task.DueDate.IsZero() {
					m.State.InputBuffer = task.DueDate.Format("2006-01-02")
				}
				m.State.InputPlaceholder = "📅 Format: YYYY-MM-DD (e.g., 2026-02-15)"
			}
			return m, nil

		case "c":
			// Complete task
			if len(m.State.Tasks) > 0 && m.State.CurrentTaskIndex < len(m.State.Tasks) {
				taskID := m.State.Tasks[m.State.CurrentTaskIndex].ID
				m.State.Tasks = ToggleTaskStatus(m.State.Tasks, taskID)
				SaveTasks(m.State.Tasks)
			}
			return m, nil

		case "s":
			// Search mode
			m.State.InputMode = true
			m.State.InputBuffer = ""
			m.State.InputPlaceholder = "Search tasks..."
			m.State.EditingTaskID = 0
			return m, nil

		case "f":
			// Filter mode - cycle through filters
			if m.State.FilterStatus == "" {
				m.State.FilterStatus = StatusPending
			} else if m.State.FilterStatus == StatusPending {
				m.State.FilterStatus = StatusCompleted
			} else {
				m.State.FilterStatus = ""
			}
			return m, nil

		case "tab":
			// Cycle through sort options
			switch m.State.SortBy {
			case "":
				m.State.SortBy = "priority"
			case "priority":
				m.State.SortBy = "duedate"
			case "duedate":
				m.State.SortBy = "created"
			case "created":
				m.State.SortBy = ""
			}
			// Apply sort to the actual task list
			if m.State.SortBy != "" {
				m.State.Tasks = SortTasks(m.State.Tasks, m.State.SortBy)
				// Reset selection to first task after sort
				if len(m.State.Tasks) > 0 {
					m.State.CurrentTaskIndex = 0
				}
			}
			return m, nil

		case "?":
			m.State.ShowStats = !m.State.ShowStats
			return m, nil

		case "shift+h", "h":
			// Set priority High
			if len(m.State.Tasks) > 0 && m.State.CurrentTaskIndex < len(m.State.Tasks) {
				task := m.State.Tasks[m.State.CurrentTaskIndex]
				selectedTaskID := task.ID
				task.Priority = PriorityHigh
				m.State.Tasks = UpdateTask(m.State.Tasks, task.ID, task)
				// Re-sort if sorting is enabled
				if m.State.SortBy != "" {
					m.State.Tasks = SortTasks(m.State.Tasks, m.State.SortBy)
				}
				SaveTasks(m.State.Tasks)
				// Find and keep selection on same task ID
				for i, t := range m.State.Tasks {
					if t.ID == selectedTaskID {
						m.State.CurrentTaskIndex = i
						break
					}
				}
			}
			return m, nil

		case "m", "M":
			// Set priority Medium
			if len(m.State.Tasks) > 0 && m.State.CurrentTaskIndex < len(m.State.Tasks) {
				task := m.State.Tasks[m.State.CurrentTaskIndex]
				selectedTaskID := task.ID
				task.Priority = PriorityMedium
				m.State.Tasks = UpdateTask(m.State.Tasks, task.ID, task)
				// Re-sort if sorting is enabled
				if m.State.SortBy != "" {
					m.State.Tasks = SortTasks(m.State.Tasks, m.State.SortBy)
				}
				SaveTasks(m.State.Tasks)
				// Find and keep selection on same task ID
				for i, t := range m.State.Tasks {
					if t.ID == selectedTaskID {
						m.State.CurrentTaskIndex = i
						break
					}
				}
			}
			return m, nil

		case "l", "L":
			// Set priority Low
			if len(m.State.Tasks) > 0 && m.State.CurrentTaskIndex < len(m.State.Tasks) {
				task := m.State.Tasks[m.State.CurrentTaskIndex]
				selectedTaskID := task.ID
				task.Priority = PriorityLow
				m.State.Tasks = UpdateTask(m.State.Tasks, task.ID, task)
				// Re-sort if sorting is enabled
				if m.State.SortBy != "" {
					m.State.Tasks = SortTasks(m.State.Tasks, m.State.SortBy)
				}
				SaveTasks(m.State.Tasks)
				// Find and keep selection on same task ID
				for i, t := range m.State.Tasks {
					if t.ID == selectedTaskID {
						m.State.CurrentTaskIndex = i
						break
					}
				}
			}
			return m, nil

		case "up":
			if !m.State.InputMode && len(m.State.Tasks) > 0 {
				if m.State.CurrentTaskIndex > 0 {
					m.State.CurrentTaskIndex--
				}
			}
			return m, nil

		case "down":
			if !m.State.InputMode && len(m.State.Tasks) > 0 {
				if m.State.CurrentTaskIndex < len(m.State.Tasks)-1 {
					m.State.CurrentTaskIndex++
				}
			}
			return m, nil

		case "enter":
			// Only handle in non-input mode
			return m, nil

		case "esc":
			// Clear search
			m.State.SearchQuery = ""
			return m, nil

		}

	case tea.WindowSizeMsg:
		// Handle window resize
		return m, nil
	}

	return m, nil
}

// View renders the UI
func (m Model) View() string {
	// Show auth screens if not logged in
	if !m.AuthState.IsLoggedIn {
		switch m.AuthState.AuthMode {
		case AuthModeLogin:
			return renderLoginScreen(m.AuthState)
		case AuthModeRegister:
			return renderRegisterScreen(m.AuthState)
		case AuthModeCAPTCHA:
			return renderCAPTCHAScreen(m.AuthState)
		}
	}

	// Show TODO app (when logged in)
	output := renderHeader() + "\n\n"

	// Main content layout
	mainContent := ""

	if m.State.InputMode {
		// Show input modal
		inputBox := renderInputModal(m.State.InputPlaceholder, m.State.InputBuffer, true)
		mainContent = centerContent(inputBox)

		// Show error message if any
		if m.State.ErrorMessage != "" {
			errorBox := lipgloss.NewStyle().
				Foreground(ColorError).
				Bold(true).
				Padding(0, 1).
				Render(m.State.ErrorMessage)
			mainContent += "\n\n" + centerContent(errorBox)
		}
	} else {
		// Show tasks list (with search filter if active)
		tasksList := renderTasksList(m.State, 20)
		mainContent = tasksList

		// Show filter status
		if m.State.FilterStatus != "" {
			filterInfo := fmt.Sprintf("🔍 Filter: %s | Sort: %s", m.State.FilterStatus, m.State.SortBy)
			filterStyle := lipgloss.NewStyle().
				Foreground(ColorAccent1).
				Italic(true).
				Padding(0, 1)
			mainContent += "\n\n" + filterStyle.Render(filterInfo)
		}

		// Show search status
		if m.State.SearchQuery != "" {
			searchInfo := fmt.Sprintf("🔎 Searching: %s", m.State.SearchQuery)
			searchStyle := lipgloss.NewStyle().
				Foreground(ColorAccent2).
				Italic(true).
				Padding(0, 1)
			mainContent += "\n\n" + searchStyle.Render(searchInfo)
		}
	}

	output += mainContent + "\n\n"

	// Sidebar stats or help
	if m.State.ShowStats {
		output += renderStats(m.State) + "\n\n"
	} else {
		output += renderHelp() + "\n\n"
	}

	output += renderFooter(m.State)

	return output
}

func centerContent(content string) string {
	lines := strings.Split(content, "\n")
	var result []string
	for _, line := range lines {
		padding := (WindowWidth - len(line)) / 2
		if padding < 0 {
			padding = 0
		}
		result = append(result, strings.Repeat(" ", padding)+line)
	}
	return strings.Join(result, "\n")
}

// handleAuthInput handles keyboard input during authentication
func (m Model) handleAuthInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch m.AuthState.AuthMode {
		case AuthModeLogin:
			return m.handleLoginInput(msg)
		case AuthModeRegister:
			return m.handleRegisterInput(msg)
		case AuthModeCAPTCHA:
			return m.handleCAPTCHAInput(msg)
		}
	case tea.WindowSizeMsg:
		// Handle window resize
		return m, nil
	}
	return m, nil
}

// handleLoginInput handles login screen input
func (m Model) handleLoginInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "tab":
		// Switch focus between fields
		if m.AuthState.FocusedField == "username" {
			m.AuthState.FocusedField = "password"
		} else {
			m.AuthState.FocusedField = "username"
		}
		return m, nil

	case "enter":
		// Attempt login
		if m.AuthState.UsernameInput == "" || m.AuthState.PasswordInput == "" {
			m.AuthState.ErrorMessage = "Username and password required"
			return m, nil
		}

		user, err := HandleLogin(m.AuthState.UsernameInput, m.AuthState.PasswordInput)
		if err != nil {
			m.AuthState.ErrorMessage = err.Error()
			m.AuthState.PasswordInput = ""
			return m, nil
		}

		// Login successful, generate CAPTCHA
		m.AuthState.CurrentUser = user
		m.AuthState.CurrentCAPTCHA = GenerateRandomCAPTCHA()
		m.AuthState.AuthMode = AuthModeCAPTCHA
		m.AuthState.CAPTCHAInput = ""
		m.AuthState.CAPTCHAAttempts = 0
		m.AuthState.ErrorMessage = ""
		m.AuthState.SuccessMessage = ""
		return m, nil

	case "backspace":
		if m.AuthState.FocusedField == "password" {
			if len(m.AuthState.PasswordInput) > 0 {
				m.AuthState.PasswordInput = m.AuthState.PasswordInput[:len(m.AuthState.PasswordInput)-1]
			}
		} else {
			if len(m.AuthState.UsernameInput) > 0 {
				m.AuthState.UsernameInput = m.AuthState.UsernameInput[:len(m.AuthState.UsernameInput)-1]
			}
		}
		return m, nil

	case "space":
		if m.AuthState.FocusedField == "password" {
			m.AuthState.PasswordInput += " "
		} else {
			m.AuthState.UsernameInput += " "
		}
		return m, nil

	default:
		// Allow navigation to register screen with '2' key at any time
		switch msg.String() {
		case "2":
			// Switch to register
			m.AuthState.AuthMode = AuthModeRegister
			m.AuthState.UsernameInput = ""
			// EmailInput removed
			m.AuthState.PasswordInput = ""
			m.AuthState.PasswordConfirm = ""
			m.AuthState.ErrorMessage = ""
			m.AuthState.SuccessMessage = ""
			m.AuthState.FocusedField = "username"
			return m, nil
		}

		// ...existing code...
		// Check if it's a printable character - if so, add to input field
		if len(msg.Runes) > 0 {
			for _, r := range msg.Runes {
				if m.AuthState.FocusedField == "password" {
					m.AuthState.PasswordInput += string(r)
				} else {
					m.AuthState.UsernameInput += string(r)
				}
			}
			return m, nil
		}
		return m, nil
	}
}

// handleRegisterInput handles register screen input
func (m Model) handleRegisterInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "tab":
		// Switch between fields (no email)
		switch m.AuthState.FocusedField {
		case "username":
			m.AuthState.FocusedField = "password"
		case "password":
			m.AuthState.FocusedField = "confirm"
		case "confirm":
			m.AuthState.FocusedField = "username"
		default:
			m.AuthState.FocusedField = "username"
		}
		return m, nil

	case "esc":
		// Back to login
		m.AuthState.AuthMode = AuthModeLogin
		m.AuthState.UsernameInput = ""
		m.AuthState.PasswordInput = ""
		m.AuthState.PasswordConfirm = ""
		m.AuthState.ErrorMessage = ""
		m.AuthState.SuccessMessage = ""
		m.AuthState.FocusedField = "username"
		return m, nil

	case "enter":
		// Attempt registration
		if m.AuthState.UsernameInput == "" || m.AuthState.PasswordInput == "" {
			m.AuthState.ErrorMessage = "All fields required"
			return m, nil
		}

		if m.AuthState.PasswordInput != m.AuthState.PasswordConfirm {
			m.AuthState.ErrorMessage = "Passwords do not match"
			m.AuthState.PasswordInput = ""
			m.AuthState.PasswordConfirm = ""
			return m, nil
		}

		user, err := HandleRegister(m.AuthState.UsernameInput, m.AuthState.PasswordInput, m.AuthState.PasswordConfirm)
		if err != nil {
			m.AuthState.ErrorMessage = err.Error()
			m.AuthState.PasswordInput = ""
			m.AuthState.PasswordConfirm = ""
			return m, nil
		}

		// Registration successful, go to login
		m.AuthState.AuthMode = AuthModeLogin
		m.AuthState.UsernameInput = user.Username
		m.AuthState.PasswordInput = ""
		m.AuthState.PasswordConfirm = ""
		m.AuthState.ErrorMessage = ""
		m.AuthState.SuccessMessage = "Account created! Please log in."
		m.AuthState.FocusedField = "password"
		return m, nil

	case "backspace":
		if m.AuthState.FocusedField == "confirm" {
			if len(m.AuthState.PasswordConfirm) > 0 {
				m.AuthState.PasswordConfirm = m.AuthState.PasswordConfirm[:len(m.AuthState.PasswordConfirm)-1]
			}
		} else if m.AuthState.FocusedField == "password" {
			if len(m.AuthState.PasswordInput) > 0 {
				m.AuthState.PasswordInput = m.AuthState.PasswordInput[:len(m.AuthState.PasswordInput)-1]
			}
		} else {
			if len(m.AuthState.UsernameInput) > 0 {
				m.AuthState.UsernameInput = m.AuthState.UsernameInput[:len(m.AuthState.UsernameInput)-1]
			}
		}
		return m, nil

	case "space":
		if m.AuthState.FocusedField == "confirm" {
			m.AuthState.PasswordConfirm += " "
		} else if m.AuthState.FocusedField == "password" {
			m.AuthState.PasswordInput += " "
		} else {
			m.AuthState.UsernameInput += " "
		}
		return m, nil

	default:
		// Allow navigation to login screen with '1' key at any time
		switch msg.String() {
		case "1":
			// Back to login
			m.AuthState.AuthMode = AuthModeLogin
			m.AuthState.UsernameInput = ""
			// EmailInput removed
			m.AuthState.PasswordInput = ""
			m.AuthState.PasswordConfirm = ""
			m.AuthState.ErrorMessage = ""
			m.AuthState.SuccessMessage = ""
			m.AuthState.FocusedField = "username"
			return m, nil
		}

		// ...existing code...
		// Check if it's a printable character - if so, add to input field
		if len(msg.Runes) > 0 {
			for _, r := range msg.Runes {
				if m.AuthState.FocusedField == "confirm" {
					if r != '1' && r != '2' {
						m.AuthState.PasswordConfirm += string(r)
					}
				} else if m.AuthState.FocusedField == "password" {
					if r != '1' && r != '2' {
						m.AuthState.PasswordInput += string(r)
					}
				} else {
					m.AuthState.UsernameInput += string(r)
				}
			}
			return m, nil
		}
		return m, nil
	}
}

// handleCAPTCHAInput handles CAPTCHA screen input
func (m Model) handleCAPTCHAInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "r":
		// Retry - generate new CAPTCHA
		m.AuthState.CurrentCAPTCHA = GenerateRandomCAPTCHA()
		m.AuthState.CAPTCHAInput = ""
		m.AuthState.CAPTCHAAttempts = 0
		m.AuthState.ErrorMessage = ""
		return m, nil

	case "enter":
		// Check answer
		if m.AuthState.CAPTCHAInput == "" {
			m.AuthState.ErrorMessage = "Please enter an answer"
			return m, nil
		}

		if VerifyCAPTCHA(m.AuthState.CurrentCAPTCHA, m.AuthState.CAPTCHAInput) {
			// CAPTCHA passed, create session
			session := CreateUserSession(m.AuthState.CurrentUser)
			m.AuthState.CurrentSession = session
			m.AuthState.IsLoggedIn = true
			m.AuthState.AuthMode = AuthModeMain
			m.AuthState.SuccessMessage = "Welcome! Loading your tasks..."
			return m, nil
		}

		// Wrong answer
		m.AuthState.CAPTCHAAttempts++
		if m.AuthState.CAPTCHAAttempts >= 3 {
			m.AuthState.ErrorMessage = "Too many attempts. Please try again."
			m.AuthState.AuthMode = AuthModeLogin
			m.AuthState.UsernameInput = ""
			m.AuthState.PasswordInput = ""
			m.AuthState.CAPTCHAInput = ""
			m.AuthState.CAPTCHAAttempts = 0
		} else {
			m.AuthState.ErrorMessage = fmt.Sprintf("Incorrect answer (Attempt %d/3)", m.AuthState.CAPTCHAAttempts)
			m.AuthState.CAPTCHAInput = ""
		}
		return m, nil

	case "backspace":
		if len(m.AuthState.CAPTCHAInput) > 0 {
			m.AuthState.CAPTCHAInput = m.AuthState.CAPTCHAInput[:len(m.AuthState.CAPTCHAInput)-1]
		}
		return m, nil

	case "space":
		m.AuthState.CAPTCHAInput += " "
		return m, nil

	default:
		if len(msg.Runes) > 0 {
			for _, r := range msg.Runes {
				m.AuthState.CAPTCHAInput += string(r)
			}
		}
		return m, nil
	}
}
