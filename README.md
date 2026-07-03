# Task Tracker CLI

![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go\&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-green.svg)
![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Linux%20%7C%20macOS-blue)
![Status](https://img.shields.io/badge/Status-Completed-success)
![CLI](https://img.shields.io/badge/Type-CLI-orange)

A simple command-line task tracker written in **Go**.


Task Tracker CLI helps you manage your daily tasks directly from the terminal. Tasks are stored locally in a JSON file, making the application lightweight and easy to use without any external dependencies.

## Features

* ✅ Add tasks
* ✏️ Update existing tasks
* 🗑️ Delete tasks
* 🚀 Mark tasks as **in progress**
* ✔️ Mark tasks as **done**
* 📋 List all tasks
* 🔍 Filter tasks by status (`todo`, `in-progress`, `done`)
* 💾 Automatically creates and manages `tasks.json`
* ⚠️ Input validation and error handling

## Project Structure

```text
go-task-tracker/
├── cmd/
│   └── task-cli/
│       └── main.go
├── internal/
│   ├── cli/
│   ├── storage/
│   └── task/
├── go.mod
└── README.md
```

## Requirements

* Go 1.24 or later

## Installation

Install the CLI using Go:

```bash
go install github.com/8Whoknow3/go-task-tracker/cmd/task-cli@latest
```

Make sure your Go binary directory is included in your system `PATH`.

## Running Without Installation

Clone the repository:

```bash
git clone https://github.com/8Whoknow3/go-task-tracker.git
cd go-task-tracker
```

Run directly:

```bash
go run ./cmd/task-cli help
```

Or build the executable:

```bash
go build -o task-cli ./cmd/task-cli
```

Windows:

```powershell
.\task-cli.exe help
```

Linux/macOS:

```bash
./task-cli help
```

## Usage

### Add a task

```bash
task-cli add "Buy groceries"
```

Output:

```text
Task added successfully (ID: 1)
```

---

### List all tasks

```bash
task-cli list
```

---

### List tasks by status

```bash
task-cli list todo
```

```bash
task-cli list in-progress
```

```bash
task-cli list done
```

---

### Update a task

```bash
task-cli update 1 "Buy groceries and cook dinner"
```

---

### Delete a task

```bash
task-cli delete 1
```

---

### Mark a task as in progress

```bash
task-cli mark-in-progress 1
```

---

### Mark a task as done

```bash
task-cli mark-done 1
```

## Task Format

Tasks are stored in `tasks.json`.

Example:

```json
[
  {
    "id": 1,
    "description": "Buy groceries",
    "status": "todo",
    "created_at": "2026-07-03T19:30:00Z",
    "updated_at": "2026-07-03T19:30:00Z"
  }
]
```

## Technologies

* Go
* Go Standard Library
* JSON
* Command Line Interface (CLI)

## Future Improvements

* Task priorities
* Due dates
* Search tasks
* Sort tasks
* Colored terminal output
* Unit tests
* Import/Export functionality

## License

This project is licensed under the MIT License.
