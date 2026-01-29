package main

import (
	"encoding/json"
	"os"
	"time"
)

const TasksFile = "tasks.json"

// SaveTasks saves all tasks to JSON file
func SaveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(TasksFile, data, 0644)
}

// LoadTasks loads all tasks from JSON file
func LoadTasks() ([]Task, error) {
	data, err := os.ReadFile(TasksFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []Task{}, nil
		}
		return nil, err
	}

	var tasks []Task
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

// GetNextTaskID returns the next available task ID
func GetNextTaskID(tasks []Task) int {
	maxID := 0
	for _, task := range tasks {
		if task.ID > maxID {
			maxID = task.ID
		}
	}
	return maxID + 1
}

// FilterTasks filters tasks based on criteria
func FilterTasks(tasks []Task, options FilterOptions) []Task {
	var filtered []Task

	for _, task := range tasks {
		// Search filter
		if options.SearchQuery != "" {
			if !contains(task.Title, options.SearchQuery) && !contains(task.Notes, options.SearchQuery) {
				continue
			}
		}

		// Category filter
		if options.Category != "" && task.Category != options.Category {
			continue
		}

		// Priority filter
		if options.Priority != "" && task.Priority != options.Priority {
			continue
		}

		// Status filter
		if options.Status != "" && task.Status != options.Status {
			continue
		}

		filtered = append(filtered, task)
	}

	return filtered
}

// SortTasks sorts tasks based on criteria
func SortTasks(tasks []Task, sortBy string) []Task {
	result := make([]Task, len(tasks))
	copy(result, tasks)

	switch sortBy {
	case "priority":
		// Sort by priority: High > Medium > Low
		for i := 0; i < len(result); i++ {
			for j := i + 1; j < len(result); j++ {
				if getPriorityValue(result[i].Priority) < getPriorityValue(result[j].Priority) {
					result[i], result[j] = result[j], result[i]
				}
			}
		}
	case "duedate":
		// Sort by due date (nearest first, no due date last)
		for i := 0; i < len(result); i++ {
			for j := i + 1; j < len(result); j++ {
				iTime := result[i].DueDate
				jTime := result[j].DueDate

				if iTime.IsZero() {
					iTime = time.Now().AddDate(1, 0, 0)
				}
				if jTime.IsZero() {
					jTime = time.Now().AddDate(1, 0, 0)
				}

				if iTime.After(jTime) {
					result[i], result[j] = result[j], result[i]
				}
			}
		}
	case "created":
		// Sort by creation date (newest first)
		for i := 0; i < len(result); i++ {
			for j := i + 1; j < len(result); j++ {
				if result[i].CreatedAt.Before(result[j].CreatedAt) {
					result[i], result[j] = result[j], result[i]
				}
			}
		}
	}

	return result
}

func getPriorityValue(p Priority) int {
	switch p {
	case PriorityHigh:
		return 3
	case PriorityMedium:
		return 2
	case PriorityLow:
		return 1
	default:
		return 0
	}
}

func contains(s, substr string) bool {
	for i := 0; i < len(s)-len(substr)+1; i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// GetCategories returns all unique categories
func GetCategories(tasks []Task) []string {
	categories := make(map[string]bool)
	for _, task := range tasks {
		if task.Category != "" {
			categories[task.Category] = true
		}
	}

	var result []string
	for cat := range categories {
		result = append(result, cat)
	}
	return result
}

// CreateTask creates a new task
func CreateTask(title, category string, priority Priority) Task {
	return Task{
		ID:        0, // Will be assigned when added
		Title:     title,
		Category:  category,
		Priority:  priority,
		Status:    StatusPending,
		DueDate:   time.Time{},
		CreatedAt: time.Now(),
		Notes:     "",
	}
}

// UpdateTask updates an existing task
func UpdateTask(tasks []Task, id int, updatedTask Task) []Task {
	for i, task := range tasks {
		if task.ID == id {
			tasks[i] = updatedTask
			break
		}
	}
	return tasks
}

// DeleteTask removes a task by ID
func DeleteTask(tasks []Task, id int) []Task {
	for i, task := range tasks {
		if task.ID == id {
			return append(tasks[:i], tasks[i+1:]...)
		}
	}
	return tasks
}

// FindTask finds a task by ID
func FindTask(tasks []Task, id int) *Task {
	for i, task := range tasks {
		if task.ID == id {
			return &tasks[i]
		}
	}
	return nil
}

// ToggleTaskStatus toggles task completion
func ToggleTaskStatus(tasks []Task, id int) []Task {
	for i, task := range tasks {
		if task.ID == id {
			if task.Status == StatusCompleted {
				tasks[i].Status = StatusPending
			} else {
				tasks[i].Status = StatusCompleted
			}
			break
		}
	}
	return tasks
}

// ParseDueDate parses a date string in YYYY-MM-DD format and returns a time.Time
func ParseDueDate(dateStr string) (time.Time, error) {
	if dateStr == "" {
		return time.Time{}, nil
	}
	return time.Parse("2006-01-02", dateStr)
}
