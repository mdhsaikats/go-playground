```markdown
<div align="center">

# ✅ gotodo

**A lightweight CLI task manager written in Go.**

[![Cobra CLI](https://img.shields.io/badge/Powered%20by-Cobra-2496ED?style=flat-square)](https://github.com/spf13/cobra)

[Installation](#-installation) • [Usage](#-usage) • [Storage](#-storage) • [Architecture](#-architecture)

</div>

---

## ✨ Overview

**gotodo** lets you manage tasks from your terminal. Built with Go and [Cobra](https://github.com/spf13/cobra), it builds into a standalone executable and stores tasks in a JSON file in the current working directory.

### Key Highlights
- ⚡ **Native executable** — Build a standalone binary with Go.
- 💾 **JSON storage** — Tasks are saved in a readable `task.json` file.
- 🧩 **Simple commands** — Add, list, complete, and delete tasks.

---

## 📦 Installation

### Prerequisite

Install the Go version specified in [`go.mod`](go.mod) ([Download Go](https://go.dev/dl/)).

### Install

Run this from the directory containing `go.mod`:

```powershell
go install .
```

Make sure Go's install directory (`go env GOBIN`, or `go env GOPATH` + `\bin` if `GOBIN` is unset) is on your `PATH`.

### Build locally

On Windows:

```powershell
go build -o gotodo.exe .
.\gotodo.exe --help
```

---

## 🚀 Usage

| Command | Description | Example |
| --- | --- | --- |
| `gotodo add <description>` | Create a new task | `gotodo add Ship v1.0 release` |
| `gotodo list` | Display all tasks and their status | `gotodo list` |
| `gotodo done <id>` | Mark a task as completed | `gotodo done 1` |
| `gotodo delete <id>` | Permanently delete a task | `gotodo delete 1` |
| `gotodo --help` | Show help and command usage | `gotodo --help` |

Task IDs are shown by `gotodo list`. If you recently built or installed gotodo and `delete` is reported as an unknown command, make sure your shell is running the updated executable.

### Quick Walkthrough

Example using a fresh task list:

```bash
# Add a task
$ gotodo add Buy groceries
Added #1: Buy groceries

# View your current list
$ gotodo list
[ ] 1: Buy groceries

# Complete task #1
$ gotodo done 1
Completed #1: Buy groceries

# Delete task #1
$ gotodo delete 1
Deleted #1: Buy groceries

# The list is now empty
$ gotodo list
No tasks found.
```

## 💾 Storage

Tasks are stored in `task.json` in the current working directory. Running gotodo from another directory uses a different `task.json` file. Back up this file if you want to preserve your tasks.

## 🏗️ Architecture

```text
gotodo/
├── go.mod            # Module and Go dependencies
├── main.go           # Application entry point
└── cmd/
    ├── root.go       # Root Cobra command
    ├── storage.go    # JSON persistence
    ├── add.go        # Add a task
    ├── list.go       # List tasks
    ├── done.go       # Complete a task
    └── delete.go     # Delete a task
```

## 🗺️ Possible future improvements

- Clear completed tasks in one command
- Add priorities and due dates
- Add colored terminal output


```