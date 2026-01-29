package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

const (
	WindowHeight = 40
	WindowWidth  = 120
)

var (
	// Gradient colors
	ColorDarkBg    = lipgloss.Color("#0a0e27")
	ColorPrimaryBg = lipgloss.Color("#1a1f3a")
	ColorAccent1   = lipgloss.Color("#00d9ff")
	ColorAccent2   = lipgloss.Color("#ff006e")
	ColorAccent3   = lipgloss.Color("#8338ec")
	ColorSuccess   = lipgloss.Color("#06ffa5")
	ColorWarning   = lipgloss.Color("#ffbe0b")
	ColorError     = lipgloss.Color("#ff006e")
	ColorText      = lipgloss.Color("#ffffff")
	ColorTextMuted = lipgloss.Color("#a0aec0")
)

// Gradient rainbow effect
func getGradientColor(index, total int) lipgloss.Color {
	colors := []lipgloss.Color{
		lipgloss.Color("#00d9ff"),
		lipgloss.Color("#8338ec"),
		lipgloss.Color("#ff006e"),
		lipgloss.Color("#ffbe0b"),
		lipgloss.Color("#06ffa5"),
	}
	return colors[index%len(colors)]
}

// Render header with gradient
func renderHeader() string {
	title := "✨ ADVANCED TODO TUI ✨"

	headerStyle := lipgloss.NewStyle().
		Background(ColorPrimaryBg).
		Foreground(ColorAccent1).
		Bold(true).
		Padding(1, 2).
		Width(WindowWidth).
		Align(lipgloss.Center).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(ColorAccent3)

	return headerStyle.Render(title)
}

// Render footer with gradient info
func renderFooter(state AppState) string {
	now := time.Now().Format("2006-01-02 15:04:05")
	completed := 0
	for _, task := range state.Tasks {
		if task.Status == StatusCompleted {
			completed++
		}
	}

	info := fmt.Sprintf("Tasks: %d | Completed: %d | Time: %s", len(state.Tasks), completed, now)

	footerStyle := lipgloss.NewStyle().
		Background(ColorDarkBg).
		Foreground(ColorTextMuted).
		Padding(0, 2).
		Width(WindowWidth).
		Align(lipgloss.Center).
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(ColorAccent2)

	return footerStyle.Render(info)
}

// Render single task with gradient based on priority
func renderTask(task Task, isSelected bool, width int) string {
	var priorityColor lipgloss.Color
	var statusSymbol string

	switch task.Priority {
	case PriorityHigh:
		priorityColor = ColorError
	case PriorityMedium:
		priorityColor = ColorWarning
	case PriorityLow:
		priorityColor = ColorSuccess
	}

	if task.Status == StatusCompleted {
		statusSymbol = lipgloss.NewStyle().Foreground(ColorSuccess).Render("✓")
	} else {
		statusSymbol = lipgloss.NewStyle().Foreground(ColorTextMuted).Render("○")
	}

	// Task title
	taskTitle := task.Title
	if len(taskTitle) > width-40 {
		taskTitle = taskTitle[:width-43] + "..."
	}

	// Due date and expiration check
	dueDateStr := "No due date"
	isExpired := false
	if !task.DueDate.IsZero() {
		dueDateStr = task.DueDate.Format("2006-01-02")
		if time.Now().After(task.DueDate) && task.Status != StatusCompleted {
			isExpired = true
			dueDateStr += " [EXPIRED]"
		}
	}

	taskText := fmt.Sprintf("%s %s | %s | [%s] | Due: %s",
		statusSymbol, taskTitle, task.Category, task.Priority, dueDateStr)

	bgColor := ColorPrimaryBg
	fgColor := ColorText
	if isExpired {
		bgColor = ColorError
		fgColor = ColorText
	}
	if isSelected {
		bgColor = ColorAccent3
		fgColor = ColorDarkBg
	}

	taskStyle := lipgloss.NewStyle().
		Background(bgColor).
		Foreground(fgColor).
		Padding(0, 1).
		Width(width - 2)

	borderStyle := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(priorityColor).
		Padding(0, 1)

	return borderStyle.Render(taskStyle.Render(taskText))
}

// Render stats panel
func renderStats(state AppState) string {
	total := len(state.Tasks)
	completed := 0
	pending := 0
	highPriority := 0

	for _, task := range state.Tasks {
		if task.Status == StatusCompleted {
			completed++
		} else {
			pending++
		}
		if task.Priority == PriorityHigh {
			highPriority++
		}
	}

	completionRate := 0
	if total > 0 {
		completionRate = (completed * 100) / total
	}

	stats := fmt.Sprintf(`
╔════════════════════╗
║   📊 STATISTICS    ║
║  Total: %d          ║
║  Completed: %d      ║
║  Pending: %d        ║
║  High Priority: %d  ║
║  Completion: %d%%   ║
╚════════════════════╝
`, total, completed, pending, highPriority, completionRate)

	statsStyle := lipgloss.NewStyle().
		Background(ColorDarkBg).
		Foreground(ColorAccent1).
		Padding(0, 1).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorAccent2)

	return statsStyle.Render(stats)
}

// Render help section
func renderHelp() string {
	helpText := `
COMMANDS:
  [n] New Task      [e] Edit       [d] Delete     [c] Complete
  [s] Search        [f] Filter     [q] Quit       [?] Help
  [↑/↓] Navigate    [Enter] Select [ESC] Cancel
  [H] High          [M] Medium     [L] Low Priority
  [Tab] Sort        [u] Due Date   [esc] Clear Search
`

	helpStyle := lipgloss.NewStyle().
		Background(ColorDarkBg).
		Foreground(ColorTextMuted).
		Padding(0, 1).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorAccent1)

	return helpStyle.Render(helpText)
}

// Render input modal
func renderInputModal(placeholder, value string, isActive bool) string {
	inputStyle := lipgloss.NewStyle().
		Background(ColorPrimaryBg).
		Foreground(ColorText).
		Padding(1).
		Width(60).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorAccent1)

	if isActive {
		inputStyle = inputStyle.BorderForeground(ColorAccent2)
	}

	input := value
	if input == "" {
		input = placeholder
	}

	return inputStyle.Render(input + " █")
}

// Render info message
func renderInfoMessage(msg string, msgType string) string {
	color := ColorSuccess
	if msgType == "error" {
		color = ColorError
	} else if msgType == "warning" {
		color = ColorWarning
	}

	msgStyle := lipgloss.NewStyle().
		Background(ColorPrimaryBg).
		Foreground(color).
		Padding(0, 1).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(color)

	return msgStyle.Render(msg)
}

// Get priority color
func getPriorityColor(priority Priority) lipgloss.Color {
	switch priority {
	case PriorityHigh:
		return ColorError
	case PriorityMedium:
		return ColorWarning
	case PriorityLow:
		return ColorSuccess
	default:
		return ColorTextMuted
	}
}

// Render category pill
func renderCategoryPill(category string) string {
	pillStyle := lipgloss.NewStyle().
		Background(ColorAccent3).
		Foreground(ColorDarkBg).
		Padding(0, 1).
		Bold(true)

	return pillStyle.Render(category)
}

// Render filtered tasks list
func renderTasksList(state AppState, maxHeight int) string {
	if len(state.Tasks) == 0 {
		emptyStyle := lipgloss.NewStyle().
			Foreground(ColorTextMuted).
			Italic(true).
			Padding(2).
			Align(lipgloss.Center)

		return emptyStyle.Render("No tasks yet. Press 'n' to create one!")
	}

	var taskLines []string
	visibleCount := 0

	for i, task := range state.Tasks {
		if visibleCount >= maxHeight-3 {
			taskLines = append(taskLines, "... and more tasks")
			break
		}

		isSelected := state.CurrentTaskIndex == i
		line := renderTask(task, isSelected, WindowWidth-4)
		taskLines = append(taskLines, line)
		visibleCount++
	}

	return strings.Join(taskLines, "\n")
}
