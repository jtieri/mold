package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestCompletionCommandStructure(t *testing.T) {
	if completionCmd.Use != "completion [bash|zsh|fish]" {
		t.Errorf("completionCmd.Use = %q, want %q", completionCmd.Use, "completion [bash|zsh|fish]")
	}
	if completionCmd.Short == "" {
		t.Error("completionCmd.Short is empty")
	}

	// Verify subcommands exist.
	names := make(map[string]bool)
	for _, c := range completionCmd.Commands() {
		names[c.Name()] = true
	}
	for _, want := range []string{"bash", "zsh", "fish"} {
		if !names[want] {
			t.Errorf("completionCmd missing subcommand %q", want)
		}
	}
}

func TestCompletionBash(t *testing.T) {
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"completion", "bash"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "bash") {
		t.Error("bash completion output does not look like a bash script")
	}
	if len(out) < 100 {
		t.Errorf("bash completion output too short (%d bytes), expected a real script", len(out))
	}
}

func TestCompletionZsh(t *testing.T) {
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"completion", "zsh"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "zsh") {
		t.Error("zsh completion output does not look like a zsh script")
	}
	if len(out) < 100 {
		t.Errorf("zsh completion output too short (%d bytes), expected a real script", len(out))
	}
}

func TestCompletionFish(t *testing.T) {
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs([]string{"completion", "fish"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "fish") {
		t.Error("fish completion output does not look like a fish script")
	}
	if len(out) < 100 {
		t.Errorf("fish completion output too short (%d bytes), expected a real script", len(out))
	}
}

func TestCompletionBashHelpInstructions(t *testing.T) {
	if !strings.Contains(completionBashCmd.Long, "bashrc") {
		t.Error("bash completion help missing installation instructions")
	}
}

func TestCompletionZshHelpInstructions(t *testing.T) {
	if !strings.Contains(completionZshCmd.Long, "zshrc") {
		t.Error("zsh completion help missing installation instructions")
	}
}

func TestCompletionFishHelpInstructions(t *testing.T) {
	if !strings.Contains(completionFishCmd.Long, "completions/mold.fish") {
		t.Error("fish completion help missing installation instructions")
	}
}

func TestCompletionRegisteredOnRoot(t *testing.T) {
	names := make(map[string]bool)
	for _, c := range rootCmd.Commands() {
		names[c.Name()] = true
	}
	if !names["completion"] {
		t.Error("rootCmd missing 'completion' subcommand")
	}
}

func TestCompleteKitNames(t *testing.T) {
	names, directive := completeKitNames(nil, nil, "")
	if directive != 4 { // cobra.ShellCompDirectiveNoFileComp == 4
		t.Errorf("directive = %d, want ShellCompDirectiveNoFileComp (4)", directive)
	}
	if len(names) == 0 {
		t.Error("completeKitNames returned no names")
	}
	// Should include built-in kits.
	nameSet := make(map[string]bool)
	for _, n := range names {
		nameSet[n] = true
	}
	if !nameSet["original"] {
		t.Error("completeKitNames missing 'original'")
	}
	if !nameSet["beads"] {
		t.Error("completeKitNames missing 'beads'")
	}
}

func TestCompleteStackNames(t *testing.T) {
	names, directive := completeStackNames(nil, nil, "")
	if directive != 4 {
		t.Errorf("directive = %d, want ShellCompDirectiveNoFileComp (4)", directive)
	}
	want := map[string]bool{"go": true, "rust": true, "next": true, "bare": true}
	for _, n := range names {
		delete(want, n)
	}
	for missing := range want {
		t.Errorf("completeStackNames missing %q", missing)
	}
}

func TestCompleteToolNames(t *testing.T) {
	names, directive := completeToolNames(nil, nil, "")
	if directive != 4 {
		t.Errorf("directive = %d, want ShellCompDirectiveNoFileComp (4)", directive)
	}
	want := map[string]bool{
		"claude": true, "codex": true, "cursor": true, "cline": true,
		"windsurf": true, "copilot": true, "aider": true, "gemini": true, "all": true,
	}
	for _, n := range names {
		delete(want, n)
	}
	for missing := range want {
		t.Errorf("completeToolNames missing %q", missing)
	}
}

func TestNewCommandFlagCompletionRegistered(t *testing.T) {
	// Verify the flags exist on newCmd (completion functions are registered at init time).
	for _, flag := range []string{"kit", "stack", "tools"} {
		if newCmd.Flags().Lookup(flag) == nil {
			t.Errorf("newCmd missing flag %q", flag)
		}
	}
}

func TestInitCommandFlagCompletionRegistered(t *testing.T) {
	for _, flag := range []string{"stack", "tools"} {
		if initCmd.Flags().Lookup(flag) == nil {
			t.Errorf("initCmd missing flag %q", flag)
		}
	}
}
