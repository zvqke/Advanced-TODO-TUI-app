# 🚀 Advanced TODO TUI - Golang Edition

A beautiful, feature-rich Terminal User Interface (TUI) todo application built with Golang. Featuring gorgeous gradient styling, smooth animations, and powerful task management.

## ✨ Features

- **Beautiful Gradient UI** - Stunning cyberpunk-inspired color scheme with smooth gradients
- **Task Management** - Create, edit, delete, and complete tasks
- **Priority Levels** - Set tasks as High, Medium, or Low priority
- **Categories** - Organize tasks by categories
- **Due Dates** - Track task deadlines
- **Search & Filter** - Find tasks quickly with search and filtering
- **Multiple Sort Options** - Sort by priority, due date, or creation time
- **Statistics Dashboard** - View completion stats and task overview
- **Data Persistence** - Auto-save tasks to JSON
- **Keyboard-driven** - Fast navigation with intuitive shortcuts

## 🎮 Controls

| Key | Action |
|-----|--------|
| `n` | New Task |
| `e` | Edit Task |
| `d` | Delete Task |
| `c` | Complete/Toggle Task |
| `s` | Search Tasks |
| `f` | Filter by Status |
| `tab` | Cycle Sort (Priority → Due Date → Created) |
| `1` | Set Priority High |
| `2` | Set Priority Medium |
| `3` | Set Priority Low |
| `h` | Toggle Stats/Help |
| `↑/↓` | Navigate Tasks |
| `enter` | Confirm Action |
| `esc` | Cancel |
| `q` | Quit |

## 🛠️ Installation

### Prerequisites
- Go 1.21 or higher

### Build from Source

```bash
cd todo-tui
go mod tidy
go build -o todo-tui
./todo-tui
```

### Windows
```bash
go build -o todo-tui.exe
.\todo-tui.exe
```

## 📁 Project Structure

```
todo-tui/
├── main.go          # TUI event handling and rendering
├── app.go           # Application entry point
├── models.go        # Data structures
├── styles.go        # UI styling and rendering functions
├── tasks.go         # Task management and persistence
├── go.mod           # Go module file
└── tasks.json       # Auto-generated task database
```

## 💾 Data Persistence

All tasks are automatically saved to `tasks.json` in the application directory. The file is updated whenever you:
- Create a new task
- Edit an existing task
- Delete a task
- Toggle task completion

## 🎨 Color Scheme

The app uses a beautiful cyberpunk color palette:
- **Primary Background**: Deep blue (`#1a1f3a`)
- **Accent 1**: Cyan (`#00d9ff`)
- **Accent 2**: Hot Pink (`#ff006e`)
- **Accent 3**: Purple (`#8338ec`)
- **Success**: Neon Green (`#06ffa5`)
- **Warning**: Gold (`#ffbe0b`)
- **Error**: Red (`#ff006e`)

## 🚀 Usage Examples

### Create a New Task
1. Press `n`
2. Type your task title
3. Press `enter`

### Complete a Task
1. Navigate to the task using `↑/↓`
2. Press `c` to toggle completion

### Set Task Priority
1. Select a task
2. Press `1` for High, `2` for Medium, or `3` for Low

### Search Tasks
1. Press `s`
2. Type your search query
3. The list will filter in real-time

### Filter by Status
1. Press `f` to cycle through filters:
   - All tasks
   - Pending tasks
   - Completed tasks

### Change Sort Order
1. Press `tab` to cycle through:
   - Priority (High → Low)
   - Due Date (Nearest first)
   - Creation Time (Newest first)

## 📊 Statistics

Press `h` to toggle between the help panel and the statistics dashboard showing:
- Total number of tasks
- Completed tasks
- Pending tasks
- High priority tasks
- Completion percentage

## 🔧 Future Enhancements

- [ ] Recurring tasks
- [ ] Tags/Labels
- [ ] Task categories with customization
- [ ] Due date editing via TUI
- [ ] Notes on tasks
- [ ] Export to CSV/MD
- [ ] Dark/Light themes
- [ ] Task templates

## 📝 License

MIT License - Feel free to use and modify!

## 💬 Tips

- The app will run smoothly in most terminal emulators
- For best experience, use a terminal with 24-bit color support
- Press `?` for help at any time
- Use `esc` to cancel any input operation

Enjoy your productivity boost! 🎯
