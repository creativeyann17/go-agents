package agents

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestListAndRemoveCustomConfigs(t *testing.T) {
	root := t.TempDir()
	// Seed two profiles for claude, one for grok.
	mustMk := func(agent Agent, name string) {
		t.Helper()
		p := filepath.Join(CustomConfigsDir(root, agent), name)
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	mustMk(AgentClaude, "work")
	mustMk(AgentClaude, "play")
	mustMk(AgentGrok, "only")

	names, err := ListCustomConfigs(AgentClaude, root)
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 2 {
		t.Fatalf("claude names = %v", names)
	}
	seen := map[string]bool{}
	for _, n := range names {
		seen[n] = true
	}
	if !seen["work"] || !seen["play"] {
		t.Fatalf("unexpected names %v", names)
	}

	gNames, err := ListCustomConfigs(AgentGrok, root)
	if err != nil || len(gNames) != 1 || gNames[0] != "only" {
		t.Fatalf("grok = %v err %v", gNames, err)
	}

	// Empty agent tree.
	emptyRoot := t.TempDir()
	empty, err := ListCustomConfigs(AgentClaude, emptyRoot)
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty list = %v err %v", empty, err)
	}

	if err := RemoveCustomConfig(AgentClaude, "work", root); err != nil {
		t.Fatal(err)
	}
	names, err = ListCustomConfigs(AgentClaude, root)
	if err != nil || len(names) != 1 || names[0] != "play" {
		t.Fatalf("after rm work: %v err %v", names, err)
	}

	// Missing profile.
	err = RemoveCustomConfig(AgentClaude, "nope", root)
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestRemoveCustomConfigRejectsBadName(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"", "a/b", "..", "."} {
		if err := RemoveCustomConfig(AgentClaude, name, root); err == nil {
			t.Fatalf("expected error for name %q", name)
		}
	}
}

func TestListCustomConfigsInvalidAgent(t *testing.T) {
	if _, err := ListCustomConfigs(Agent("nope"), t.TempDir()); err == nil {
		t.Fatal("expected invalid agent")
	}
}

func TestCustomConfigsDir(t *testing.T) {
	got := CustomConfigsDir("/data", AgentClaude)
	want := filepath.Join("/data", "configs", "claude")
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
