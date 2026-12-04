package parser

import (
	"os"
	"path/filepath"
	"testing"

	"katenary.io/internal/logger"
)

const composeFile = `
services:
  app:
    image: nginx:latest
`

func setupTest() (string, error) {
	// write the composeFile to a temporary file
	tmpDir, err := os.MkdirTemp("", "katenary-test-parse")
	if err != nil {
		return "", err
	}
	writeFile := filepath.Join(tmpDir, "compose.yaml")
	writeErr := os.WriteFile(writeFile, []byte(composeFile), 0644)
	return writeFile, writeErr
}

func tearDownTest(tmpDir string) {
	if tmpDir != "" {
		if err := os.RemoveAll(tmpDir); err != nil {
			logger.Fatalf("Failed to remove temporary directory %s: %s", tmpDir, err.Error())
		}
	}
}

func TestParse(t *testing.T) {
	file, err := setupTest()
	dirname := filepath.Dir(file)
	currentDir, _ := os.Getwd()
	if err := os.Chdir(dirname); err != nil {
		t.Fatalf("Failed to change directory to %s: %s", dirname, err.Error())
	}
	defer func() {
		tearDownTest(dirname)
		if err := os.Chdir(currentDir); err != nil {
			t.Fatalf("Failed to change back to original directory %s: %s", currentDir, err.Error())
		}
	}()

	if err != nil {
		t.Fatalf("Failed to setup test: %s", err.Error())
	}

	Project, err := Parse(nil, nil)
	if err != nil {
		t.Fatalf("Failed to parse compose file: %s", err.Error())
	}
	if Project == nil {
		t.Fatal("Expected project to be not nil")
	}
}

func TestParseAppendsOverrideFile(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)

	base := "services:\n  app:\n    image: nginx:latest\n"
	override := "services:\n  app:\n    environment:\n      FOO: bar\n"
	if err := os.WriteFile("compose.yaml", []byte(base), 0o644); err != nil {
		t.Fatalf("Failed to write compose file: %s", err.Error())
	}
	if err := os.WriteFile("compose.katenary.yaml", []byte(override), 0o644); err != nil {
		t.Fatalf("Failed to write override file: %s", err.Error())
	}

	// Explicitly giving the compose file must not prevent the override file
	// discovery (the CLI always provides compose file names).
	project, err := Parse(nil, nil, "compose.yaml")
	if err != nil {
		t.Fatalf("Failed to parse compose files: %s", err.Error())
	}

	svc, ok := project.Services["app"]
	if !ok {
		t.Fatal("Expected service app to be present")
	}
	if v := svc.Environment["FOO"]; v == nil || *v != "bar" {
		t.Errorf("Expected override environment FOO=bar, got %#v", svc.Environment)
	}
	if len(project.ComposeFiles) != 2 {
		t.Errorf("Expected 2 compose files, got %v", project.ComposeFiles)
	}
}
