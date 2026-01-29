package main

import (
	"time"
)

type Priority string

const (
	PriorityLow    Priority = "Low"
	PriorityMedium Priority = "Medium"
	PriorityHigh   Priority = "High"
)

type TaskStatus string

const (
	StatusPending   TaskStatus = "Pending"
	StatusCompleted TaskStatus = "Completed"
)

type Task struct {
	ID        int
	Title     string
	Category  string
	Priority  Priority
	Status    TaskStatus
	DueDate   time.Time
	CreatedAt time.Time
	Notes     string
}

type AppState struct {
	Tasks                []Task
	CurrentTaskIndex     int
	InputMode            bool
	InputBuffer          string
	InputPlaceholder     string
	SearchQuery          string
	FilterCategory       string
	FilterPriority       Priority
	FilterStatus         TaskStatus
	SortBy               string // "priority", "duedate", "created"
	ShowStats            bool
	SelectedCategoryEdit string
	SelectedPriorityEdit Priority
	SelectedStatusEdit   TaskStatus
	EditingTaskID        int
	EditingField         string // "title", "category", "priority", "status", "duedate", "notes"
	ModalMode            bool
	ModalContent         string
	ErrorMessage         string
	ErrorTimeout         int
}

type FilterOptions struct {
	Category    string
	Priority    Priority
	Status      TaskStatus
	SearchQuery string
}
