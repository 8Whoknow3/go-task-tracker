package cli

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/8Whoknow3/go-task-tracker/internal/storage"
	"github.com/8Whoknow3/go-task-tracker/internal/task"
)

func Run(args []string) {
	if len(args) < 2 {
		printHelp()
		return
	}

	switch command := args[1]; command {
	case "add":
		addTask(args)
	case "list":
		listTasks(args)
	case "update":
		updateTask(args)
	case "delete":
		deleteTask(args)
	case "mark-done":
		markDone(args)
	case "mark-in-progress":
		markInProgress(args)
	case "help":
		printHelp()
	default:
		fmt.Println("Unknown command.")
		printHelp()
	}
}

func printHelp() {
	fmt.Println(`Task Tracker CLI

Usage:
    task-cli <command> [arguments]
	or
	go run . <command> [arguments]

Commands:
    add <description>              Add a new task
    list                           List all tasks
    list todo                      List todo tasks
    list in-progress               List in-progress tasks
    list done                      List completed tasks
    update <id> <description>      Update a task
    delete <id>                    Delete a task
    mark-in-progress <id>          Mark a task as in progress
    mark-done <id>                 Mark a task as done
    help                           Show this help message
`)
}

func parseID(arg string) (int, error) {
	id, err := strconv.Atoi(arg)
	if err != nil {
		return 0, fmt.Errorf("invalid task ID: %q", arg)
	}
	return id, nil
}

func addTask(args []string) {
	if len(args) < 3 {
		fmt.Println("Usage: add <description>")
		return
	}

	description := strings.Join(args[2:], " ")

	tasks, err := storage.LoadTasks()
	if err != nil {
		fmt.Println(err)
		return
	}

	lastID := 0
	if len(tasks) > 0 {
		lastID = tasks[len(tasks)-1].ID
	}

	now := time.Now()

	newTask := task.Task{
		ID:          lastID + 1,
		Description: description,
		Status:      task.Todo,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	tasks = append(tasks, newTask)

	if err := storage.SaveTasks(tasks); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("Task added successfully (ID: %d)\n", newTask.ID)
}

func printTask(t task.Task) {
	fmt.Printf(
		"[%d] %-12s %s\n",
		t.ID,
		t.Status,
		t.Description,
	)
}

func listTasks(args []string) {
	tasks, err := storage.LoadTasks()
	if err != nil {
		fmt.Println(err)
		return
	}

	var status string
	if len(args) >= 3 {
		status = args[2]
	}

	switch status {
	case "", task.Todo, task.InProgress, task.Done:
	default:
		fmt.Println("Invalid status. Use: todo, in-progress, or done.")
		return
	}

	if len(tasks) == 0 {
		fmt.Println("No tasks found.")
		return
	}

	if status == "" {
		for _, t := range tasks {
			printTask(t)
		}
		return
	}

	for _, t := range tasks {
		if t.Status == status {
			printTask(t)
		}
	}
}

func findTaskByID(tasks []task.Task, id int) (int, bool) {
	for i := range tasks {
		if tasks[i].ID == id {
			return i, true
		}
	}
	return -1, false

}

func updateTask(args []string) {
	if len(args) < 4 {
		fmt.Println("Usage: update <id> <description>")
		return
	}

	id, err := parseID(args[2])
	if err != nil {
		fmt.Println(err)
		return
	}

	description := strings.Join(args[3:], " ")

	tasks, err := storage.LoadTasks()
	if err != nil {
		fmt.Println(err)
		return
	}

	taskIndex, found := findTaskByID(tasks, id)

	if !found {
		fmt.Printf("Task with ID %d not found.\n", id)
		return
	}

	tasks[taskIndex].Description = description
	tasks[taskIndex].UpdatedAt = time.Now()

	if err := storage.SaveTasks(tasks); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Task updated successfully.")
}

func deleteTask(args []string) {
	if len(args) < 3 {
		fmt.Println("Usage: delete <id>")
		return
	}
	id, err := parseID(args[2])
	if err != nil {
		fmt.Println(err)
		return
	}
	tasks, err := storage.LoadTasks()
	if err != nil {
		fmt.Println(err)
		return
	}

	taskIndex, found := findTaskByID(tasks, id)
	if !found {
		fmt.Printf("Task with ID %d not found.\n", id)
		return
	}

	tasks = append(tasks[:taskIndex], tasks[taskIndex+1:]...)

	if err := storage.SaveTasks(tasks); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Task deleted successfully.")
}

func changeTaskStatus(tasks []task.Task, id int, status string) error {
	index, found := findTaskByID(tasks, id)
	if !found {
		return fmt.Errorf("task with ID %d not found", id)
	}

	tasks[index].Status = status
	tasks[index].UpdatedAt = time.Now()

	return nil
}

func markDone(args []string) {
	if len(args) < 3 {
		fmt.Println("Usage: mark-done <id>")
		return
	}
	id, err := parseID(args[2])
	if err != nil {
		fmt.Println(err)
		return
	}

	tasks, err := storage.LoadTasks()
	if err != nil {
		fmt.Println(err)
		return
	}

	err = changeTaskStatus(tasks, id, task.Done)
	if err != nil {
		fmt.Println(err)
		return
	}

	err = storage.SaveTasks(tasks)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Task marked done successfully.")
}

func markInProgress(args []string) {
	if len(args) < 3 {
		fmt.Println("Usage: mark-in-progress <id>")
		return
	}

	id, err := parseID(args[2])
	if err != nil {
		fmt.Println(err)
		return
	}

	tasks, err := storage.LoadTasks()
	if err != nil {
		fmt.Println(err)
		return
	}

	err = changeTaskStatus(tasks, id, task.InProgress)
	if err != nil {
		fmt.Println(err)
		return
	}

	err = storage.SaveTasks(tasks)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Task marked in-progress successfully.")
}
