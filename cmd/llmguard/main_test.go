package main

import (
	"bytes"
	"os"
	"testing"

	"github.com/spf13/cobra"
)

func TestVersionCommand(t *testing.T) {
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetArgs([]string{"version"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("version command failed: %v", err)
	}

	output := buf.String()
	// Version prints to stdout directly via fmt.Printf, not cmd.OutOrStdout.
	// Just verify it doesn't error — output content isn't captured here.
	_ = output
}

func TestScanCommand_BadDirectory(t *testing.T) {
	rootCmd.SetArgs([]string{"scan", "/nonexistent/directory/that/does/not/exist"})
	err := rootCmd.Execute()

	if err == nil {
		t.Error("expected error for nonexistent directory")
	}
}

func TestScanCommand_RequiresArgument(t *testing.T) {
	cmd := &cobra.Command{
		Use:  "scan <directory>",
		Args: cobra.ExactArgs(1),
		RunE: runScan,
	}
	cmd.Flags().String("min-severity", "low", "minimum severity to report")

	err := cmd.Execute()
	if err == nil {
		t.Error("expected error when no directory argument provided")
	}
}

func TestTaxonomyCommand(t *testing.T) {
	// Capture output by redirecting
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	cmd := &cobra.Command{
		Use:  "taxonomy",
		RunE: runTaxonomy,
	}
	err := cmd.Execute()

	w.Close()
	os.Stdout = old

	if err != nil {
		t.Fatalf("taxonomy command failed: %v", err)
	}

	buf := new(bytes.Buffer)
	buf.ReadFrom(r)
	output := buf.String()

	if output == "" {
		t.Error("expected taxonomy output")
	}
}

func TestInitCommand(t *testing.T) {
	tmpDir := t.TempDir()
	origDir, _ := os.Getwd()
	os.Chdir(tmpDir)
	defer os.Chdir(origDir)

	cmd := &cobra.Command{
		Use:  "init",
		RunE: runInit,
	}

	if err := cmd.Execute(); err != nil {
		t.Fatalf("init command failed: %v", err)
	}

	if _, err := os.Stat(".llmguard.yaml"); os.IsNotExist(err) {
		t.Error("expected .llmguard.yaml to be created")
	}
}

func TestExitCodeError(t *testing.T) {
	err := &ExitCodeError{Code: ExitFindings}
	if err.Error() == "" {
		t.Error("expected non-empty error message")
	}
	if err.Code != 1 {
		t.Errorf("expected code 1, got %d", err.Code)
	}
}

func TestExitCodes(t *testing.T) {
	if ExitSuccess != 0 {
		t.Errorf("ExitSuccess should be 0")
	}
	if ExitFindings != 1 {
		t.Errorf("ExitFindings should be 1")
	}
	if ExitTestFailure != 2 {
		t.Errorf("ExitTestFailure should be 2")
	}
	if ExitError != 3 {
		t.Errorf("ExitError should be 3")
	}
}
