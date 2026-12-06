package internal

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/go-netcore/core"

	"github.com/go-netcore/clix"
)

func newInitHandlerForTest(t *testing.T) *InitHandler {
	t.Helper()
	options := core.New[*InitOptionsHandler]()
	collection := core.New[*clix.OptionsCollection]()
	handler := core.New[*InitHandler](options, collection)
	handler.Configure()
	if err := options.name("app"); err != nil {
		t.Fatal(err)
	}
	return handler
}

func TestInitHandlerUsageUsesNctoolCommand(t *testing.T) {
	handler := newInitHandlerForTest(t)
	if got, want := handler.Usage(), "nctool init [options] [argument]"; got != want {
		t.Fatalf("Usage() = %q, want %q", got, want)
	}
}

func changeWorkingDirectory(t *testing.T, directory string) {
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

func TestInitHandlerGeneratesSafeProject(t *testing.T) {
	base := t.TempDir()
	changeWorkingDirectory(t, base)
	handler := newInitHandlerForTest(t)
	if _, err := handler.InvokeWithError(context{name: "app"}); err != nil {
		t.Fatal(err)
	}

	mainSource, err := os.ReadFile(filepath.Join(base, "app", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mainSource), `GNC_ENVIRONMENT`) || strings.Contains(string(mainSource), `UseUrls(`) {
		t.Fatalf("main template is not production safe:\n%s", mainSource)
	}
	startupSource, err := os.ReadFile(filepath.Join(base, "app", "internal", "startup.go"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(startupSource), `123465`) || strings.Contains(string(startupSource), `ClockSkew: time.Hour * 1440`) {
		t.Fatalf("startup template still contains insecure JWT defaults:\n%s", startupSource)
	}
	if !strings.Contains(string(startupSource), `signingKey()`) || !strings.Contains(string(startupSource), `time.Minute * 5`) {
		t.Fatalf("startup template does not use the hardened JWT configuration:\n%s", startupSource)
	}
	controllerSource, err := os.ReadFile(filepath.Join(base, "app", "controller", "user.go"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(controllerSource), `gonetcore`) || strings.Contains(string(controllerSource), `"go-netcore"`) {
		t.Fatalf("controller template contains fixed credentials:\n%s", controllerSource)
	}
	if !strings.Contains(string(controllerSource), `GNC_DEMO_USERNAME`) || !strings.Contains(string(controllerSource), `claimTypes.Role`) {
		t.Fatalf("controller template does not use environment credentials and role claims:\n%s", controllerSource)
	}
	moduleSource, err := os.ReadFile(filepath.Join(base, "app", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	moduleText := string(moduleSource)
	if !strings.Contains(moduleText, "module app") || !strings.Contains(moduleText, "go 1.21") {
		t.Fatalf("generated go.mod has invalid module settings:\n%s", moduleText)
	}
	for _, dependency := range []string{
		"github.com/go-netcore/ghost v1.0.1",
		"github.com/go-netcore/mvc v1.0.1",
		"github.com/go-netcore/options v1.0.1",
		"github.com/go-netcore/security v1.0.1",
		"github.com/go-netcore/static v1.0.1",
		"github.com/go-netcore/swago v1.0.1",
	} {
		if !strings.Contains(moduleText, dependency) {
			t.Errorf("generated go.mod is missing %q:\n%s", dependency, moduleText)
		}
	}

	info, err := os.Stat(filepath.Join(base, "app", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0644 {
		t.Fatalf("generated file mode = %o, want 644", info.Mode().Perm())
	}
	info, err = os.Stat(filepath.Join(base, "app"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0755 {
		t.Fatalf("generated directory mode = %o, want 755", info.Mode().Perm())
	}
}

func TestInitHandlerRejectsTraversalWithoutWriting(t *testing.T) {
	base := t.TempDir()
	changeWorkingDirectory(t, base)
	handler := newInitHandlerForTest(t)
	if _, err := handler.InvokeWithError(context{name: "../escaped"}); err == nil {
		t.Fatal("traversal name was accepted")
	}
	entries, err := os.ReadDir(base)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("traversal attempt left files: %#v", entries)
	}
}

func TestInitHandlerCleansStagingDirectoryWhenGenerationFails(t *testing.T) {
	base := t.TempDir()
	changeWorkingDirectory(t, base)
	handler := newInitHandlerForTest(t)
	expected := errors.New("synthetic generation failure")
	handler._invokers["d_c"] = func(context) error { return expected }

	if _, err := handler.InvokeWithError(context{name: "app"}); !errors.Is(err, expected) {
		t.Fatalf("InvokeWithError error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(base, "app")); !os.IsNotExist(err) {
		t.Fatalf("failed generation published a project: %v", err)
	}
	entries, err := os.ReadDir(base)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("failed generation left staging artifacts: %#v", entries)
	}
}

func TestInitHandlerDoesNotPublishWhenTargetAppearsDuringGeneration(t *testing.T) {
	base := t.TempDir()
	changeWorkingDirectory(t, base)
	handler := newInitHandlerForTest(t)
	handler._invokers["d_i"] = func(context) error {
		return os.Mkdir(handler._targetDir, 0755)
	}

	if _, err := handler.InvokeWithError(context{name: "app"}); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("InvokeWithError error = %v", err)
	}
	if info, err := os.Stat(filepath.Join(base, "app")); err != nil || !info.IsDir() {
		t.Fatalf("existing target was modified: info=%v err=%v", info, err)
	}
	entries, err := os.ReadDir(base)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "app" {
		t.Fatalf("failed commit left staging artifacts: %#v", entries)
	}
}

func TestInitHandlerGeneratesViewTemplate(t *testing.T) {
	base := t.TempDir()
	changeWorkingDirectory(t, base)
	handler := newInitHandlerForTest(t)
	if _, err := handler.InvokeWithError(context{name: "viewapp", view: true}); err != nil {
		t.Fatal(err)
	}

	expected := []string{
		"main.go",
		"go.mod",
		"app.json",
		"internal/startup.go",
		"controller/home.go",
		"views/home/index.html",
		"wwwroot/css/site.css",
		"wwwroot/js/site.js",
		"wwwroot/image/favicon-16x16.png",
		"wwwroot/image/favicon-32x32.png",
	}
	for _, relative := range expected {
		if _, err := os.Stat(filepath.Join(base, "viewapp", filepath.FromSlash(relative))); err != nil {
			t.Errorf("generated view project is missing %s: %v", relative, err)
		}
	}

	startup, err := os.ReadFile(filepath.Join(base, "viewapp", "internal", "startup.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(startup), "RequireRoleClaim(\"admin\")") {
		t.Fatalf("view startup template does not enforce the admin role:\n%s", startup)
	}
	if entries, err := os.ReadDir(base); err != nil {
		t.Fatal(err)
	} else if got := directoryNames(entries); !reflect.DeepEqual(got, []string{"viewapp"}) {
		t.Fatalf("view generation left unexpected entries: %#v", got)
	}
}

func directoryNames(entries []os.DirEntry) []string {
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}
