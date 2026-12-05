package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete [task ID]",
	Short: "Delete Task after completed",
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
				deleteText := tasks[i].Text
				tasks = append(tasks[:i], tasks[i+1:]...)

				if err := saveTasks(tasks); err != nil {
					return err
				}
				fmt.Printf("Deleted #%d: %s\n", id, deleteText)
				return nil

			}
		}
		return fmt.Errorf("task #%d not found", id)
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
