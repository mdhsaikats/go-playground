package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

var doneCmd = &cobra.Command{
	Use:   "done [task ID]",
	Short: "Mark a task as completed",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("invalid task ID: %s", args[0])
		}

		tasks, err := loadTasks()
		if err != nil {
			return err
		}

		for i := range tasks {
			if tasks[i].ID == id {
				tasks[i].Done = true
				if err := saveTasks(tasks); err != nil {
					return err
				}
				fmt.Printf("Completed #%d: %s\n", id, tasks[i].Text)
				return nil
			}
		}
		return fmt.Errorf("task #%d not found", id)
	},
}

func init() {
	rootCmd.AddCommand(doneCmd)
}
