package internal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateProjectNameAcceptsSafeNames(t *testing.T) {
	for _, name := range []string{"app", "my-app", "app_1", "A.B"} {
		t.Run(name, func(t *testing.T) {
			if err := validateProjectName(name); err != nil {
				t.Fatalf("validateProjectName(%q) = %v", name, err)
			}
		})
	}
}

func TestValidateProjectNameRejectsUnsafeNames(t *testing.T) {
	for _, name := range []string{
		"", " app", "app ", ".", "..", "../app", "/app", `app\child`, "app/child",
		"app name", "-app", ".app", "app.", "app ", "CON", "con.txt", "app\x00",
	} {
		t.Run(name, func(t *testing.T) {
			if err := validateProjectName(name); err == nil {
				t.Fatalf("validateProjectName(%q) returned nil", name)
			}
		})
	}
}

func TestResolveProjectTargetStaysInsideBase(t *testing.T) {
	base := t.TempDir()
	target, err := resolveProjectTarget(base, "app")
	if err != nil {
		t.Fatal(err)
	}
	if target != filepath.Join(base, "app") {
		t.Fatalf("target = %q", target)
	}
	if _, err := resolveProjectTarget(base, "../app"); err == nil {
		t.Fatal("traversal was accepted")
	}
}

func TestEnsureProjectTargetRejectsExistingPath(t *testing.T) {
	base := t.TempDir()
	if err := os.Mkdir(filepath.Join(base, "app"), 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := ensureProjectTarget(base, "app"); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("ensureProjectTarget error = %v", err)
	}
}

func TestSafeJoinRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	for _, relative := range []string{"../outside", "../../outside", "/outside", `..\\outside`} {
		if _, err := safeJoin(root, relative); err == nil {
			t.Fatalf("safeJoin(%q) returned nil", relative)
		}
	}
}
