package internal

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func validateProjectName(name string) error {
	if name == "" {
		return errors.New("project name cannot be empty")
	}
	if strings.TrimSpace(name) != name {
		return fmt.Errorf("project name %q contains leading or trailing whitespace", name)
	}
	if name == "." || name == ".." {
		return fmt.Errorf("project name %q is not a valid directory name", name)
	}
	if filepath.IsAbs(name) || filepath.VolumeName(name) != "" {
		return fmt.Errorf("project name %q must be relative", name)
	}
	if strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("project name %q cannot contain path separators", name)
	}
	if strings.ContainsRune(name, 0) {
		return fmt.Errorf("project name %q contains a NUL byte", name)
	}
	for _, char := range name {
		if !isProjectNameChar(char) {
			return fmt.Errorf("project name %q contains unsupported character %q", name, char)
		}
	}
	if name[0] == '.' || name[0] == '-' {
		return fmt.Errorf("project name %q must start with a letter or digit", name)
	}
	if strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
		return fmt.Errorf("project name %q cannot end with a dot or space", name)
	}
	if isWindowsReservedName(name) {
		return fmt.Errorf("project name %q is reserved on Windows", name)
	}
	return nil
}

func isProjectNameChar(char rune) bool {
	return (char >= 'a' && char <= 'z') ||
		(char >= 'A' && char <= 'Z') ||
		(char >= '0' && char <= '9') ||
		char == '_' || char == '-' || char == '.'
}

func isWindowsReservedName(name string) bool {
	base := strings.ToUpper(strings.SplitN(name, ".", 2)[0])
	switch base {
	case "CON", "PRN", "AUX", "NUL", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
		return true
	default:
		return false
	}
}

func resolveProjectTarget(basePath, name string) (string, error) {
	if err := validateProjectName(name); err != nil {
		return "", err
	}
	absoluteBase, err := filepath.Abs(basePath)
	if err != nil {
		return "", fmt.Errorf("resolve project base directory: %w", err)
	}
	target := filepath.Clean(filepath.Join(absoluteBase, name))
	relative, err := filepath.Rel(absoluteBase, target)
	if err != nil {
		return "", fmt.Errorf("resolve project path: %w", err)
	}
	if relative == "." || relative == ".." || filepath.IsAbs(relative) ||
		strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("project path %q escapes base directory %q", target, absoluteBase)
	}
	return target, nil
}

func ensureProjectTarget(basePath, name string) (string, error) {
	target, err := resolveProjectTarget(basePath, name)
	if err != nil {
		return "", err
	}
	if _, err := os.Lstat(target); err == nil {
		return "", fmt.Errorf("the project [%s] already exists", name)
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("inspect project target %q: %w", target, err)
	}
	return target, nil
}

func safeJoin(root, relative string) (string, error) {
	if filepath.IsAbs(relative) || filepath.VolumeName(relative) != "" {
		return "", fmt.Errorf("path %q must be relative", relative)
	}
	if strings.ContainsRune(relative, '\\') {
		return "", fmt.Errorf("path %q cannot contain a backslash", relative)
	}
	clean := filepath.Clean(relative)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path %q escapes project directory", relative)
	}
	target := filepath.Join(root, clean)
	relativeTarget, err := filepath.Rel(root, target)
	if err != nil {
		return "", fmt.Errorf("resolve path %q: %w", relative, err)
	}
	if relativeTarget == ".." || strings.HasPrefix(relativeTarget, ".."+string(filepath.Separator)) || filepath.IsAbs(relativeTarget) {
		return "", fmt.Errorf("path %q escapes project directory", relative)
	}
	return target, nil
}
