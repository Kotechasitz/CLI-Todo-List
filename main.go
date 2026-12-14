package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const usage = `usage:
  todo add <title...>
  todo list
  todo done <id>
  todo delete <id>`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func todoPath() string {
	if p := os.Getenv("TODO_FILE"); p != "" {
		return p
	}
	return "tasks.json"
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	store := Store{Path: todoPath()}
	cmd, rest := args[0], args[1:]

	switch cmd {
	case "add":
		title := strings.TrimSpace(strings.Join(rest, " "))
		if title == "" {
			fmt.Fprintln(stderr, usage)
			return 2
		}
		tasks, err := store.Load()
		if err != nil {
			return fail(stderr, err)
		}
		tasks = Add(tasks, title)
		if err := store.Save(tasks); err != nil {
			return fail(stderr, err)
		}
		fmt.Fprintf(stdout, "added %d  %s\n", tasks[len(tasks)-1].ID, title)

	case "list":
		tasks, err := store.Load()
		if err != nil {
			return fail(stderr, err)
		}
		if len(tasks) == 0 {
			fmt.Fprintln(stdout, "no tasks yet, add one with: todo add <title>")
			return 0
		}
		for _, t := range tasks {
			mark := "[ ]"
			if t.Done {
				mark = "[x]"
			}
			fmt.Fprintf(stdout, "%s %d  %s\n", mark, t.ID, t.Title)
		}

	case "done", "delete":
		if len(rest) != 1 {
			fmt.Fprintln(stderr, usage)
			return 2
		}
		id, err := strconv.Atoi(rest[0])
		if err != nil {
			fmt.Fprintf(stderr, "invalid id %q\n%s\n", rest[0], usage)
			return 2
		}
		tasks, err := store.Load()
		if err != nil {
			return fail(stderr, err)
		}
		if cmd == "done" {
			tasks, err = MarkDone(tasks, id)
		} else {
			tasks, err = Delete(tasks, id)
		}
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				fmt.Fprintf(stderr, "error: no task with id %d\n", id)
				return 1
			}
			return fail(stderr, err)
		}
		if err := store.Save(tasks); err != nil {
			return fail(stderr, err)
		}
		if cmd == "done" {
			fmt.Fprintf(stdout, "done %d\n", id)
		} else {
			fmt.Fprintf(stdout, "deleted %d\n", id)
		}

	default:
		fmt.Fprintf(stderr, "unknown command %q\n%s\n", cmd, usage)
		return 2
	}
	return 0
}

func fail(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, "error:", err)
	return 1
}
