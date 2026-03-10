package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/jtieri/mold/internal/config"
)

func TestDoctorCommandStructure(t *testing.T) {
	if doctorCmd.Use != "doctor" {
		t.Errorf("doctorCmd.Use = %q, want %q", doctorCmd.Use, "doctor")
	}
	if doctorCmd.Short == "" {
		t.Error("doctorCmd.Short is empty")
	}
}

func TestDoctorRegistered(t *testing.T) {
	found := false
	for _, c := range rootCmd.Commands() {
		if c.Name() == "doctor" {
			found = true
			break
		}
	}
	if !found {
		t.Error("doctor command not registered on rootCmd")
	}
}

func TestDoctorRunsOnEmptyDir(t *testing.T) {
	config.BaseDirOverride = t.TempDir()
	t.Cleanup(func() { config.BaseDirOverride = "" })
	resetNewFlags()

	// Run doctor -- it should not panic even in an empty/temp dir.
	// We capture output to verify it contains expected check names.
	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetErr(&buf)

	rootCmd.SetArgs([]string{"doctor"})
	_ = rootCmd.Execute() // may return error due to failures, that's fine

	output := buf.String()

	// Verify output contains key check names.
	wantSubstrings := []string{
		"CLAUDE.md",
		"settings.json",
		".git",
		"Summary:",
	}
	for _, want := range wantSubstrings {
		if !strings.Contains(output, want) {
			t.Errorf("doctor output missing %q\nGot:\n%s", want, output)
		}
	}
}
