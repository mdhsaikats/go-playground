```markdown
<div align="center">

# ✅ gotodo

**A fast, zero-dependency-bloat CLI task manager written in Go.**

[![Go Version](https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Cobra CLI](https://img.shields.io/badge/Powered%20by-Cobra-2496ED?style=flat-square)](https://github.com/spf13/cobra)
[![License: MIT](https://img.shields.io/badge/License-MIT-22c55e?style=flat-square)](LICENSE)

[Installation](#-installation) • [Usage](#-usage) • [Architecture](#-architecture) • [Roadmap](#-roadmap)

</div>

---

## ✨ Overview

**gotodo** keeps your task list right where you work—inside your terminal. Built on [Cobra](https://github.com/spf13/cobra), it compiles into a single native binary and persists tasks cleanly in `~/.gotodo_tasks.json` so your list stays available from any directory.

### Key Highlights
- ⚡ **Instant Startup** — Native compiled Go binary with zero runtime overhead.
- 🌍 **Global Access** — Works from any folder on your system once installed.
- 💾 **Human-Readable Storage** — Tasks are stored in formatted JSON (`~/.gotodo_tasks.json`) for easy backup or scripting.
- 🧩 **Modular Cobra Design** — Clean subcommand separation ready for future extensions.

---

## 📦 Installation

### Prerequisites
- **Go 1.21+** installed on your machine ([Download Go](https://go.dev/dl/))

### Option 1: Install with `go install` (Recommended)

```bash
git clone [https://github.com/](https://github.com/)<your-username>/gotodo.git
cd gotodo
go install .

```

Ensure Go's `bin` directory is included in your shell `PATH`:

```bash
# Add to ~/.zshrc or ~/.bashrc (macOS / Linux)
export PATH="$PATH:$(go env GOPATH)/bin"

```

### Option 2: Build Binary Manually

```bash
go build -o gotodo .
sudo mv gotodo /usr/local/bin/

```

---

## 🚀 Usage

| Command | Description | Example |
| --- | --- | --- |
| `gotodo add <text>` | Create a new task | `gotodo add Ship v1.0 release` |
| `gotodo list` | Display all tasks and their status | `gotodo list` |
| `gotodo done <id>` | Mark a task as completed by ID | `gotodo done 1` |
| `gotodo --help` | Show help and command usage | `gotodo --help` |

### Quick Walkthrough

```bash
# Add a few tasks
$ gotodo add Buy groceries
Added #1: Buy groceries

$ gotodo add Review pull requests
Added #2: Review pull requests

# View your current list
$ gotodo list
[ ] 1: Buy groceries
[ ] 2: Review pull requests

# Complete task #1
$ gotodo done 1
Completed #1: Buy groceries

# Check updated progress
$ gotodo list
[x] 1: Buy groceries
[ ] 2: Review pull requests

```

---

## 🏗️ Architecture

```text
gotodo/
├── go.mod            # Module definition & Cobra dependency
├── main.go           # Application entry point
└── cmd/
    ├── root.go       # Top-level `gotodo` Cobra command
    ├── storage.go    # JSON persistence layer (~/.gotodo_tasks.json)
    ├── add.go        # `add` subcommand implementation
    ├── list.go       # `list` subcommand implementation
    └── done.go       # `done` subcommand implementation

```

> **Note:** Remember to update `go.mod` (`module gotodo`), `main.go` (`import "gotodo/cmd"`), `root.go` (`Use: "gotodo"`), and `storage.go` (`.gotodo_tasks.json`) to match the new project name.

---

## 🗺️ Roadmap

* [ ] `gotodo delete <id>` — Remove a task permanently
* [ ] `gotodo clear` — Purge all completed tasks
* [ ] Priority tags & due dates (`--priority high`)
* [ ] Colored terminal output

---

## 📄 License

Distributed under the **MIT License**. See `LICENSE` for more information.

```

```