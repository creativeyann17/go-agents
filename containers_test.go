package agents

import (
	"reflect"
	"strings"
	"testing"
)

func TestIsSandboxName(t *testing.T) {
	if !IsSandboxName("sandboxed-claude-abc") {
		t.Fatal("expected true")
	}
	if !IsSandboxName("sandboxed-grok-1") {
		t.Fatal("expected true")
	}
	if IsSandboxName("unrelated-quest-1") {
		t.Fatal("expected false for non-sandbox name")
	}
	if IsSandboxName("") {
		t.Fatal("empty is not sandbox")
	}
}

func TestResolveContainerName(t *testing.T) {
	if got := ResolveContainerName(AgentClaude, "sandboxed-claude-x"); got != "sandboxed-claude-x" {
		t.Fatalf("full name passthrough: %q", got)
	}
	if got := ResolveContainerName(AgentClaude, "myrun"); got != "sandboxed-claude-myrun" {
		t.Fatalf("suffix expand: %q", got)
	}
	if got := ResolveContainerName(Agent(""), "myrun"); got != "myrun" {
		t.Fatalf("no agent: %q", got)
	}
}

func TestParseContainerList(t *testing.T) {
	raw := []byte("" +
		"abc123\tsandboxed-claude-one\tgo-agents/claude:local\tUp 2 minutes\n" +
		"def456\tsandboxed-grok-two\tgo-agents/grok:local\tUp 1 second\n" +
		"zzz\tunrelated-name\tother:latest\tUp\n" +
		"\n")
	got, err := parseContainerList(raw, SandboxNamePrefix)
	if err != nil {
		t.Fatal(err)
	}
	want := []Container{
		{ID: "abc123", Name: "sandboxed-claude-one", Image: "go-agents/claude:local", Status: "Up 2 minutes"},
		{ID: "def456", Name: "sandboxed-grok-two", Image: "go-agents/grok:local", Status: "Up 1 second"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}

	// Agent-scoped prefix drops the other agent.
	got, err = parseContainerList(raw, "sandboxed-claude-")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "sandboxed-claude-one" {
		t.Fatalf("claude filter: %#v", got)
	}
}

func TestParseContainerListCommaNames(t *testing.T) {
	raw := []byte("id1\tsandboxed-claude-a,alias\timg\tUp\n")
	got, err := parseContainerList(raw, SandboxNamePrefix)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "sandboxed-claude-a" {
		t.Fatalf("got %#v", got)
	}
}

func TestKillContainerEmpty(t *testing.T) {
	if err := KillContainer("", false); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("want empty error, got %v", err)
	}
}

func TestKillContainerRefuseNonSandbox(t *testing.T) {
	err := KillContainer("postgres", false)
	if err == nil || !strings.Contains(err.Error(), "refuse") {
		t.Fatalf("want refuse error, got %v", err)
	}
}
