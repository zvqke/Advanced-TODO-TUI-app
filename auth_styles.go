package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Render login screen
func renderLoginScreen(authState AuthState) string {
	// Banner
	banner := lipgloss.NewStyle().
		Foreground(ColorAccent1).
		Bold(true).
		Padding(1, 2).
		Align(lipgloss.Center).
		Width(60).
		Render("🔐 SECURE TODO LOGIN 🔐")

	// Username field
	usernameLabel := lipgloss.NewStyle().
		Foreground(ColorAccent2).
		Bold(true).
		Render("Username:")
	usernameValue := lipgloss.NewStyle().
		Foreground(ColorText).
		Width(40).
		Render(authState.UsernameInput)
	usernameRow := lipgloss.JoinHorizontal(lipgloss.Top, usernameLabel, " ", usernameValue)

	// Password field
	passwordLabel := lipgloss.NewStyle().
		Foreground(ColorAccent2).
		Bold(true).
		Render("Password:")
	// Mask password input with asterisks
	maskedPassword := strings.Repeat("*", len(authState.PasswordInput))
	passwordValue := lipgloss.NewStyle().
		Foreground(ColorText).
		Width(40).
		Render(maskedPassword)
	passwordRow := lipgloss.JoinHorizontal(lipgloss.Top, passwordLabel, " ", passwordValue)

	// Form content
	formContent := lipgloss.JoinVertical(lipgloss.Left,
		usernameRow,
		"",
		passwordRow,
	)

	// Form box
	formBox := lipgloss.NewStyle().
		Background(ColorPrimaryBg).
		Foreground(ColorText).
		Padding(1, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorAccent1).
		Width(60).
		Render(formContent)

		// Instructions
	instructions := lipgloss.NewStyle().
		Foreground(ColorTextMuted).
		Align(lipgloss.Center).
		Width(60).
		Render("[Enter] Login   [2] Register   [q] Quit")

	// Combine all
	output := lipgloss.JoinVertical(lipgloss.Center,
		banner,
		"",
		formBox,
		"",
		instructions,
	)

	// Error message
	if authState.ErrorMessage != "" {
		errorStyle := lipgloss.NewStyle().
			Background(ColorError).
			Foreground(ColorDarkBg).
			Bold(true).
			Padding(0, 1).
			Width(60).
			Align(lipgloss.Center).
			Render("❌ " + authState.ErrorMessage)
		output = lipgloss.JoinVertical(lipgloss.Center, output, "", errorStyle)
	}

	return centerContent(output)
}

// Render register screen
func renderRegisterScreen(authState AuthState) string {
	// Banner
	banner := lipgloss.NewStyle().
		Foreground(ColorSuccess).
		Bold(true).
		Padding(1, 2).
		Align(lipgloss.Center).
		Width(60).
		Render("✨ CREATE NEW ACCOUNT ✨")

	// Username field
	usernameLabel := lipgloss.NewStyle().
		Foreground(ColorAccent2).
		Bold(true).
		Render("Username:")
	usernameValue := lipgloss.NewStyle().
		Foreground(ColorText).
		Width(40).
		Render(authState.UsernameInput)
	usernameRow := lipgloss.JoinHorizontal(lipgloss.Top, usernameLabel, " ", usernameValue)

	// Password field
	passwordLabel := lipgloss.NewStyle().
		Foreground(ColorAccent2).
		Bold(true).
		Render("Password:")
	// Mask password input with asterisks
	maskedPassword := strings.Repeat("*", len(authState.PasswordInput))
	passwordValue := lipgloss.NewStyle().
		Foreground(ColorText).
		Width(40).
		Render(maskedPassword)
	passwordRow := lipgloss.JoinHorizontal(lipgloss.Top, passwordLabel, " ", passwordValue)

	// Confirm field
	confirmLabel := lipgloss.NewStyle().
		Foreground(ColorAccent2).
		Bold(true).
		Render("Confirm:")
	maskedConfirm := strings.Repeat("*", len(authState.PasswordConfirm))
	confirmValue := lipgloss.NewStyle().
		Foreground(ColorText).
		Width(40).
		Render(maskedConfirm)
	confirmRow := lipgloss.JoinHorizontal(lipgloss.Top, confirmLabel, " ", confirmValue)

	// Form content
	formContent := lipgloss.JoinVertical(lipgloss.Left,
		usernameRow,
		"",
		passwordRow,
		"",
		confirmRow,
	)

	// Form box
	formBox := lipgloss.NewStyle().
		Background(ColorPrimaryBg).
		Foreground(ColorText).
		Padding(1, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorSuccess).
		Width(60).
		Render(formContent)

	// Password rule message
	passwordRule := lipgloss.NewStyle().
		Foreground(ColorWarning).
		Align(lipgloss.Center).
		Width(60).
		Render("Password cannot contain numbers. Only letters allowed.")

	// Instructions
	instructions := lipgloss.NewStyle().
		Foreground(ColorTextMuted).
		Align(lipgloss.Center).
		Width(60).
		Render("[Enter] Register   [1] Back to Login   [q] Quit")

	// Combine all
	output := lipgloss.JoinVertical(lipgloss.Center,
		banner,
		"",
		formBox,
		"",
		passwordRule,
		instructions,
	)

	// Error message
	if authState.ErrorMessage != "" {
		errorStyle := lipgloss.NewStyle().
			Background(ColorError).
			Foreground(ColorDarkBg).
			Bold(true).
			Padding(0, 1).
			Width(60).
			Align(lipgloss.Center).
			Render("❌ " + authState.ErrorMessage)
		output = lipgloss.JoinVertical(lipgloss.Center, output, "", errorStyle)
	}

	return centerContent(output)
}

// Render CAPTCHA challenge screen
func renderCAPTCHAScreen(authState AuthState) string {
	// Banner
	banner := lipgloss.NewStyle().
		Foreground(ColorAccent3).
		Bold(true).
		Padding(1, 2).
		Align(lipgloss.Center).
		Width(70).
		Render("🤖 SECURITY VERIFICATION 🤖")

	if authState.CurrentCAPTCHA == nil {
		loadingBox := lipgloss.NewStyle().
			Background(ColorPrimaryBg).
			Foreground(ColorText).
			Padding(1, 2).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorAccent3).
			Width(70).
			Align(lipgloss.Center).
			Render("Loading CAPTCHA...")

		output := lipgloss.JoinVertical(lipgloss.Center,
			banner,
			"",
			loadingBox,
		)
		return centerContent(output)
	}

	// Question
	questionText := wrapText(authState.CurrentCAPTCHA.Question, 60)
	questionBox := lipgloss.NewStyle().
		Foreground(ColorAccent1).
		Padding(0, 1).
		Render(questionText)

	// Answer field
	answerLabel := lipgloss.NewStyle().
		Foreground(ColorAccent2).
		Bold(true).
		Render("Your Answer:")
	answerValue := lipgloss.NewStyle().
		Foreground(ColorText).
		Width(50).
		Render(authState.CAPTCHAInput)
	answerRow := lipgloss.JoinHorizontal(lipgloss.Top, answerLabel, " ", answerValue)

	// Challenge info
	infoParts := []string{
		"Type: " + authState.CurrentCAPTCHA.Type,
		"Attempts: " + fmt.Sprintf("%d/3", authState.CAPTCHAAttempts),
	}
	infoText := strings.Join(infoParts, " | ")
	infoBox := lipgloss.NewStyle().
		Foreground(ColorTextMuted).
		Italic(true).
		Render(infoText)

	// Form content
	formContent := lipgloss.JoinVertical(lipgloss.Left,
		questionBox,
		"",
		answerRow,
		"",
		infoBox,
	)

	// Form box
	formBox := lipgloss.NewStyle().
		Background(ColorPrimaryBg).
		Foreground(ColorText).
		Padding(1, 2).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorAccent3).
		Width(70).
		Render(formContent)

	// Instructions
	instructions := lipgloss.NewStyle().
		Foreground(ColorTextMuted).
		Align(lipgloss.Center).
		Width(70).
		Render("[Enter] Submit   [Retry] New Challenge   [q] Quit")

	// Combine all
	output := lipgloss.JoinVertical(lipgloss.Center,
		banner,
		"",
		formBox,
		"",
		instructions,
	)

	// Error message
	if authState.ErrorMessage != "" {
		errorStyle := lipgloss.NewStyle().
			Background(ColorError).
			Foreground(ColorDarkBg).
			Bold(true).
			Padding(0, 1).
			Width(70).
			Align(lipgloss.Center).
			Render("❌ " + authState.ErrorMessage)
		output = lipgloss.JoinVertical(lipgloss.Center, output, "", errorStyle)
	}

	// Success message
	if authState.SuccessMessage != "" {
		successStyle := lipgloss.NewStyle().
			Background(ColorSuccess).
			Foreground(ColorDarkBg).
			Bold(true).
			Padding(0, 1).
			Width(70).
			Align(lipgloss.Center).
			Render("✓ " + authState.SuccessMessage)
		output = lipgloss.JoinVertical(lipgloss.Center, output, "", successStyle)
	}

	return centerContent(output)
}

// Render welcome screen with user info
func renderWelcomeScreen(authState AuthState) string {
	output := ""

	banner := lipgloss.NewStyle().
		Foreground(ColorSuccess).
		Bold(true).
		Padding(1, 2).
		Align(lipgloss.Center).
		Width(WindowWidth).
		Render(fmt.Sprintf("👋 WELCOME, %s! 👋", authState.CurrentUser.Username))

	output += banner + "\n\n"

	infoBox := fmt.Sprintf(`
╔═════════════════════════════════════════════╗
║         AUTHENTICATION SUCCESSFUL!          ║
╠═════════════════════════════════════════════╣
║                                             ║
║  Username: %-33s║
║  Email:    %-33s║
║  Login:    %-33s║
║                                             ║
╠═════════════════════════════════════════════╣
║  [Enter] Continue to TODO App               ║
║  [q] Quit                                   ║
╚═════════════════════════════════════════════╝`,
		authState.CurrentUser.Username,
		// Email field removed
		authState.CurrentUser.LastLogin.Format("2006-01-02 15:04"))

	output += centerContent(infoBox) + "\n"

	return output
}

// Helper to wrap long text
func wrapText(text string, width int) string {
	if len(text) <= width {
		return text
	}

	var result strings.Builder
	words := strings.Fields(text)
	currentLine := ""

	for _, word := range words {
		if len(currentLine)+len(word)+1 <= width {
			if currentLine == "" {
				currentLine = word
			} else {
				currentLine += " " + word
			}
		} else {
			if currentLine != "" {
				result.WriteString(currentLine + "\n║  ")
			}
			currentLine = word
		}
	}

	if currentLine != "" {
		result.WriteString(currentLine)
	}

	return strings.TrimSpace(result.String())
}
