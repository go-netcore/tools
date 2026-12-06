package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-netcore/clix"
)

func changeWorkingDirectoryForRun(t *testing.T, directory string) {
	t.Helper()
	previous, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(directory); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(previous); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})
}

func TestRunGeneratesProjectFromTokenizedArguments(t *testing.T) {
	for _, test := range []struct {
		name string
		args []string
	}{
		{name: "separate value", args: []string{"init", "-n", "app"}},
		{name: "equals value", args: []string{"init", "-n=app"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			base := t.TempDir()
			changeWorkingDirectoryForRun(t, base)
			if err := run(test.args); err != nil {
				t.Fatalf("run() error = %v", err)
			}
			if _, err := os.Stat(filepath.Join(base, "app", "main.go")); err != nil {
				t.Fatalf("generated main.go is missing: %v", err)
			}
			entries, err := os.ReadDir(base)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 1 || entries[0].Name() != "app" {
				t.Fatalf("run() left unexpected entries: %#v", entries)
			}
		})
	}
}

func TestRunPropagatesCommandAndValidationErrors(t *testing.T) {
	base := t.TempDir()
	changeWorkingDirectoryForRun(t, base)

	if err := run([]string{"unknown"}); !errors.Is(err, clix.ErrCommandNotFound) {
		t.Fatalf("unknown command error = %v", err)
	}
	if err := run([]string{"init"}); err == nil || !strings.Contains(err.Error(), "not found required options -n") {
		t.Fatalf("missing project name error = %v", err)
	}
	if err := run([]string{"init", "-n", "../escaped"}); err == nil {
		t.Fatal("path traversal was accepted")
	}
	entries, err := os.ReadDir(base)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("invalid CLI invocations left files: %#v", entries)
	}
}

func TestRunRejectsExistingProjectWithoutPartialOutput(t *testing.T) {
	base := t.TempDir()
	changeWorkingDirectoryForRun(t, base)
	if err := os.Mkdir(filepath.Join(base, "app"), 0755); err != nil {
		t.Fatal(err)
	}

	if err := run([]string{"init", "-n", "app"}); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("existing project error = %v", err)
	}
	entries, err := os.ReadDir(base)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "app" {
		t.Fatalf("existing project check left artifacts: %#v", entries)
	}
}
