// todo-cli (main.go)
// A simple cross-platform (Windows-ready) TODO CLI written in Go.
// Save this file as main.go, then build on Windows with:
//   go build -o todo.exe main.go
// Run examples:
//   todo.exe add "Buy milk"
//   todo.exe list
//   todo.exe done 1
//   todo.exe rm 1
// Tasks are stored in a JSON file at %USERPROFILE%\.todo-cli\tasks.json on Windows

package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	AppDirName  = ".todo-cli"
	TasksDBName = "tasks.json"
)

// Task represents a todo item
type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
	DoneAt    time.Time `json:"done_at,omitempty"`
}

// Tasks is a slice of Task
type Tasks []Task

func (t Tasks) NextID() int {
	max := 0
	for _, task := range t {
		if task.ID > max {
			max = task.ID
		}
	}
	return max + 1
}

func tasksFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	appDir := filepath.Join(home, AppDirName)
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(appDir, TasksDBName), nil
}

func loadTasks() (Tasks, error) {
	path, err := tasksFilePath()
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Tasks{}, nil
		}
		return nil, err
	}
	defer f.Close()
	var tasks Tasks
	if err := json.NewDecoder(f).Decode(&tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func saveTasks(tasks Tasks) error {
	path, err := tasksFilePath()
	if err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(tasks)
}

func addTask(title string) error {
	if strings.TrimSpace(title) == "" {
		return errors.New("empty task title")
	}
	tasks, err := loadTasks()
	if err != nil {
		return err
	}
	newTask := Task{
		ID:        tasks.NextID(),
		Title:     title,
		Done:      false,
		CreatedAt: time.Now(),
	}
	tasks = append(tasks, newTask)
	if err := saveTasks(tasks); err != nil {
		return err
	}
	fmt.Printf("Added task %d: %s\n", newTask.ID, newTask.Title)
	return nil
}

func listTasks(showAll bool) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}
	if len(tasks) == 0 {
		fmt.Println("No tasks found. Add one with: todo add \"Buy milk\"")
		return nil
	}
	fmt.Println("ID  Done  Title (created)")
	fmt.Println("--- ---- ------------------------------")
	for _, t := range tasks {
		if !showAll && t.Done {
			continue
		}
		done := " "
		if t.Done {
			done = "x"
		}
		fmt.Printf("%-3d [%-1s]  %s (%s)\n", t.ID, done, t.Title, t.CreatedAt.Format("2006-01-02 15:04"))
	}
	return nil
}

func completeTask(id int) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}
	for i := range tasks {
		if tasks[i].ID == id {
			if tasks[i].Done {
				fmt.Printf("Task %d already marked done\n", id)
				return nil
			}
			tasks[i].Done = true
			tasks[i].DoneAt = time.Now()
			if err := saveTasks(tasks); err != nil {
				return err
			}
			fmt.Printf("Marked %d done: %s\n", id, tasks[i].Title)
			return nil
		}
	}
	return fmt.Errorf("task with id %d not found", id)
}

func removeTask(id int) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}
	newTasks := Tasks{}
	found := false
	for _, t := range tasks {
		if t.ID == id {
			found = true
			continue
		}
		newTasks = append(newTasks, t)
	}
	if !found {
		return fmt.Errorf("task with id %d not found", id)
	}
	if err := saveTasks(newTasks); err != nil {
		return err
	}
	fmt.Printf("Removed task %d\n", id)
	return nil
}

func editTask(id int, newTitle string) error {
	if strings.TrimSpace(newTitle) == "" {
		return errors.New("empty new title")
	}
	tasks, err := loadTasks()
	if err != nil {
		return err
	}
	for i := range tasks {
		if tasks[i].ID == id {
			old := tasks[i].Title
			tasks[i].Title = newTitle
			if err := saveTasks(tasks); err != nil {
				return err
			}
			fmt.Printf("Edited %d:\n  from: %s\n  to:   %s\n", id, old, newTitle)
			return nil
		}
	}
	return fmt.Errorf("task with id %d not found", id)
}

func clearTasks() error {
	path, err := tasksFilePath()
	if err != nil {
		return err
	}
	// remove the file
	if err := os.Remove(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			fmt.Println("No tasks to clear")
			return nil
		}
		return err
	}
	fmt.Println("Cleared all tasks")
	return nil
}

func interactiveAdd() error {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter task title: ")
	title, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	title = strings.TrimSpace(title)
	return addTask(title)
}

func printHelp() {
	help := `todo - simple todo CLI

Usage:
  todo.exe add "task title"     Add a new task (or use interactive: todo.exe add)
  todo.exe list                  List pending tasks
  todo.exe list --all            List all tasks
  todo.exe done <id>             Mark a task done
  todo.exe rm <id>               Remove a task
  todo.exe edit <id> "new title" Edit task title
  todo.exe clear                 Clear all tasks (removes storage file)
  todo.exe help                  Show this help

Examples:
  todo.exe add "Buy milk"
  todo.exe list
  todo.exe done 1
  todo.exe rm 2

Tasks are stored in a JSON file in your user folder in a hidden directory: %USERPROFILE%\` + AppDirName + `\` + TasksDBName + `
`
	fmt.Println(help)
}

func parseID(arg string) (int, error) {
	id, err := strconv.Atoi(arg)
	if err != nil {
		return 0, fmt.Errorf("invalid id: %s", arg)
	}
	return id, nil
}

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}
	cmd := strings.ToLower(os.Args[1])
	switch cmd {
	case "add":
		if len(os.Args) == 2 {
			// interactive
			if err := interactiveAdd(); err != nil {
				fmt.Fprintln(os.Stderr, "error:", err)
				os.Exit(1)
			}
			return
		}
		// join remaining args as title
		title := strings.Join(os.Args[2:], " ")
		if err := addTask(title); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "list":
		showAll := false
		if len(os.Args) > 2 && (os.Args[2] == "--all" || os.Args[2] == "-a") {
			showAll = true
		}
		if err := listTasks(showAll); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "done":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: todo.exe done <id>")
			os.Exit(1)
		}
		id, err := parseID(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := completeTask(id); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "rm", "remove":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: todo.exe rm <id>")
			os.Exit(1)
		}
		id, err := parseID(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := removeTask(id); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "edit":
		if len(os.Args) < 4 {
			fmt.Fprintln(os.Stderr, "usage: todo.exe edit <id> \"new title\"")
			os.Exit(1)
		}
		id, err := parseID(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		newTitle := strings.Join(os.Args[3:], " ")
		if err := editTask(id, newTitle); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "clear":
		if err := clearTasks(); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case "help", "--help", "-h":
		printHelp()
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", cmd)
		printHelp()
		os.Exit(2)
	}
}
