package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
)

type Item struct {
	ID        int       `json:"id"`
	Type      string    `json:"type"`
	Content   string    `json:"content"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	NextID int    `json:"next_id"`
	Items  []Item `json:"items"`
}

func getStorePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".gotask.json"), nil
}

func loadStore() (*Store, error) {
	path, err := getStorePath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return &Store{NextID: 1, Items: []Item{}}, nil
	}
	if err != nil {
		return nil, err
	}

	var store Store
	if err := json.Unmarshal(data, &store); err != nil {
		return nil, err
	}
	return &store, nil
}

func saveStore(store *Store) error {
	path, err := getStorePath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func printUsage() {
	fmt.Println(`gotask - Simple CLI Task & Note Manager

Usage:
  gotask add <task description>   Add a new task
  gotask note <note text>         Add a new note
  gotask list [tasks|notes|all]   List items (defaults to all)
  gotask done <id>                Mark a task as completed
  gotask rm <id>                  Delete a task or note
  gotask clear                    Remove all completed tasks`)
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	store, err := loadStore()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading store: %v\n", err)
		os.Exit(1)
	}

	cmd := os.Args[1]

	switch cmd {
	case "add":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Error: task description required")
			os.Exit(1)
		}
		content := strings.Join(os.Args[2:], " ")
		item := Item{
			ID:        store.NextID,
			Type:      "task",
			Content:   content,
			Done:      false,
			CreatedAt: time.Now(),
		}
		store.Items = append(store.Items, item)
		store.NextID++
		if err := saveStore(store); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Added task #%d: %s\n", item.ID, item.Content)

	case "note":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Error: note content required")
			os.Exit(1)
		}
		content := strings.Join(os.Args[2:], " ")
		item := Item{
			ID:        store.NextID,
			Type:      "note",
			Content:   content,
			CreatedAt: time.Now(),
		}
		store.Items = append(store.Items, item)
		store.NextID++
		if err := saveStore(store); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Saved note #%d\n", item.ID)

	case "list", "ls":
		filter := "all"
		if len(os.Args) >= 3 {
			filter = os.Args[2]
		}

		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
		fmt.Fprintln(w, "ID\tTYPE\tSTATUS\tCREATED\tCONTENT")
		fmt.Fprintln(w, "--\t----\t------\t-------\t-------")

		count := 0
		for _, item := range store.Items {
			if filter == "tasks" && item.Type != "task" {
				continue
			}
			if filter == "notes" && item.Type != "note" {
				continue
			}

			status := "-"
			if item.Type == "task" {
				if item.Done {
					status = "[x]"
				} else {
					status = "[ ]"
				}
			}

			created := item.CreatedAt.Format("Jan 02 15:04")
			fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\n", item.ID, item.Type, status, created, item.Content)
			count++
		}

		if count == 0 {
			fmt.Println("No items found.")
		} else {
			w.Flush()
		}

	case "done":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Error: task ID required")
			os.Exit(1)
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error: invalid ID")
			os.Exit(1)
		}

		found := false
		for i := range store.Items {
			if store.Items[i].ID == id {
				if store.Items[i].Type != "task" {
					fmt.Fprintf(os.Stderr, "Error: item #%d is a note, not a task\n", id)
					os.Exit(1)
				}
				store.Items[i].Done = true
				found = true
				break
			}
		}

		if !found {
			fmt.Fprintf(os.Stderr, "Task #%d not found\n", id)
			os.Exit(1)
		}
		if err := saveStore(store); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Completed task #%d\n", id)

	case "rm", "delete":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Error: item ID required")
			os.Exit(1)
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error: invalid ID")
			os.Exit(1)
		}

		index := -1
		for i, item := range store.Items {
			if item.ID == id {
				index = i
				break
			}
		}

		if index == -1 {
			fmt.Fprintf(os.Stderr, "Item #%d not found\n", id)
			os.Exit(1)
		}

		store.Items = append(store.Items[:index], store.Items[index+1:]...)
		if err := saveStore(store); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Removed item #%d\n", id)

	case "clear":
		var remaining []Item
		removed := 0
		for _, item := range store.Items {
			if item.Type == "task" && item.Done {
				removed++
				continue
			}
			remaining = append(remaining, item)
		}
		store.Items = remaining
		if err := saveStore(store); err != nil {
			fmt.Fprintf(os.Stderr, "Error saving: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Cleared %d completed task(s)\n", removed)

	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", cmd)
		printUsage()
		os.Exit(1)
	}
}
