package cmd

import (
	"encoding/json"
	"errors"
	"os"
)

const storageFile = "task.json"

type Task struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

func loadTasks() ([]Task, error) {
	data, err := os.ReadFile(storageFile)
	if errors.Is(err, os.ErrNotExist) {
		return []Task{}, nil
	}

	if err != nil {
		return nil, err
	}

	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func saveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(storageFile, data, 0644)
}
