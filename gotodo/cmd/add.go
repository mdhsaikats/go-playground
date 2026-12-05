package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add [task description]",
	Short: "Add a new task",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		tasks, err := loadTasks()
		if err != nil {
			return err
		}

		nextID := 1
		if len(tasks) > 0 {
			nextID = tasks[len(tasks)-1].ID + 1
		}

		task := Task{
			ID:   nextID,
			Text: strings.Join(args, " "),
			Done: false,
		}

		tasks = append(tasks, task)

		if err := saveTasks(tasks); err != nil {
			return err
		}
		fmt.Printf("Added #%d: %s\n", task.ID, task.Text)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
}
