# Todo CLI Tool

A simple Command Line Interface (CLI) application written in Go for managing tasks. With automatic persistence in JSON format.

## Features

* **Add Tasks**: Add new items to your list via command-line arguments or standard input (pipe).
* **List Tasks**: View all tasks with status indicators (`X` for completed, ` ` for pending).
* **Complete Tasks**: Mark specific items as done by their ID.
* **Delete Tasks**: Remove items from the list.

## Installation

Ensure you have Go installed (version 1.26.1 or later recommended).
```bash
# Clone the repository
git clone git@github.com:mat-cf/todo.git

# Navigate to the project directory
cd todo

# Build the application
go build ./cmd/todo
```

## Usage

The tool uses flags to manage your tasks:

### Adding a task
Add a task directly as an argument:
```bash
./todo -add "Buy milk"
```
Or via standard input:
```bash
echo "Finish the report" | ./todo -add
```

### Listing tasks
```bash
./todo -list
```
**Output example:**
```text
  1: Buy milk
X 2: Finish the report
```

### Completing a task
Use the `-complete` flag followed by the item number:
```bash
./todo -complete 1
```

### Deleting a task
Use the `-delete` flag followed by the item number:
```bash
./todo -delete 1
```

## Configuration

By default, the application saves tasks to `.todo.json` in the current directory. You can override this by setting the `TODO_FILENAME` environment variable:
```bash
export TODO_FILENAME="custom_name.json"
./todo -list
```

