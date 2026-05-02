package todo_test

import (
	"os"
	"testing"

	"github.com/mat-cf/todo"
)

func TestAdd(t *testing.T) {
	l := todo.List{}

	taskName := "New Task"
	l.Add(taskName)

	if l[0].Task != taskName {
		t.Errorf("expected %s, got %s", taskName, l[0].Task)
	}
}

func TestComplete(t *testing.T) {
	l := todo.List{}

	taskName := "New Task"
	l.Add(taskName)

	if l[0].Task != taskName {
		t.Errorf("expected %s, got %s", taskName, l[0].Task)
	}

	if l[0].Done {
		t.Errorf("new task should not be marked as done")
	}

	err := l.Complete(1)
	if err != nil {
		t.Errorf("expected no error, got %s", err)
	}
	
	if !l[0].Done {
		t.Errorf("task should be marked as done")
	}
}

func TestDelete(t *testing.T) {
	l1 := todo.List{}
	l2 := todo.List{}

	taskName := "New Task"
	l1.Add(taskName)

	if l1[0].Task != taskName {
		t.Errorf("expected %s, got %s", taskName, l1[0].Task)
	}

	tf, err := os.CreateTemp("", "")

	if err != nil {
		t.Fatalf("failed to create temp file: %s", err)
	}
	defer func(name string) {
		err := os.Remove(name)
		if err != nil {
			t.Fatalf("failed to remove temp file: %s", err)
		}
	}(tf.Name())

	if err := l1.Save(tf.Name()); err != nil {
		t.Fatalf("failed to save list: %s", err)
	}

	if err := l2.Get(tf.Name()); err != nil {
		t.Fatalf("failed to save list: %s", err)
	}

	if l1[0].Task != l2[0].Task {
		t.Errorf("task %q should match %q task", l1[0].Task, l2[0].Task)
	}
}
