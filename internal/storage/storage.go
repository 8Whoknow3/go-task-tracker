package storage

import (
	"encoding/json"
	"os"

	"github.com/8Whoknow3/go-task-tracker/internal/task"
)

const tasksFile = "tasks.json"

func LoadTasks() ([]task.Task, error) {
	if _, err := os.Stat(tasksFile); os.IsNotExist(err) {
		if err := os.WriteFile(tasksFile, []byte("[]"), 0644); err != nil {
			return nil, err
		}
	}

	data, err := os.ReadFile(tasksFile)
	if err != nil {
		return nil, err
	}

	var tasks []task.Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}

	return tasks, nil
}

func SaveTasks(tasks []task.Task) error {
	data, err := json.MarshalIndent(tasks, "", "\t")
	if err != nil {
		return err
	}

	return os.WriteFile(tasksFile, data, 0644)
}
