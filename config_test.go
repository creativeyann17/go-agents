package agents

import (
	"path/filepath"
	"testing"
)

func TestParseConfigMode(t *testing.T) {
	for _, s := range []string{"local", "LOCAL", " memory ", "custom"} {
		if _, err := ParseConfigMode(s); err != nil {
			t.Errorf("ParseConfigMode(%q): %v", s, err)
		}
	}
	if _, err := ParseConfigMode("tmpfs"); err == nil {
		t.Fatal("expected error for unknown mode")
	}
}

func TestConfigResolveLocal(t *testing.T) {
	c := Config{Mode: ConfigModeLocal}
	got, mount, err := c.Resolve(AgentClaude, "", "/home/user")
	if err != nil {
		t.Fatal(err)
	}
	if !mount || got != filepath.Join("/home/user", ".claude") {
		t.Fatalf("local default = (%q, %v), want (/home/user/.claude, true)", got, mount)
	}

	c.HostPath = "/opt/claude-cfg"
	got, mount, err = c.Resolve(AgentClaude, "", "/home/user")
	if err != nil || !mount || got != "/opt/claude-cfg" {
		t.Fatalf("local override = (%q, %v, %v)", got, mount, err)
	}
}

func TestConfigResolveMemory(t *testing.T) {
	c := Config{Mode: ConfigModeMemory}
	got, mount, err := c.Resolve(AgentGrok, "/data", "/home/user")
	if err != nil {
		t.Fatal(err)
	}
	if mount || got != "" {
		t.Fatalf("memory = (%q, %v), want (\"\", false)", got, mount)
	}
}

func TestConfigResolveCustom(t *testing.T) {
	c := Config{Mode: ConfigModeCustom, Name: "profile-a"}
	got, mount, err := c.Resolve(AgentClaude, "/data/go-agents", "/home/user")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join("/data/go-agents", "configs", "claude", "profile-a")
	if !mount || got != want {
		t.Fatalf("custom = (%q, %v), want (%q, true)", got, mount, want)
	}

	c = Config{Mode: ConfigModeCustom, HostPath: "~/alt"}
	got, mount, err = c.Resolve(AgentGrok, "/data", "/home/user")
	if err != nil || !mount || got != filepath.Join("/home/user", "alt") {
		t.Fatalf("custom HostPath = (%q, %v, %v)", got, mount, err)
	}
}

func TestConfigResolveCustomErrors(t *testing.T) {
	if _, _, err := (Config{Mode: ConfigModeCustom}).Resolve(AgentClaude, "/data", ""); err == nil {
		t.Fatal("expected error when Name and HostPath empty")
	}
	if _, _, err := (Config{Mode: ConfigModeCustom, Name: "x"}).Resolve(AgentClaude, "", ""); err == nil {
		t.Fatal("expected error when dataRoot empty")
	}
	if _, _, err := (Config{Mode: ConfigModeCustom, Name: "a/b"}).Resolve(AgentClaude, "/data", ""); err == nil {
		t.Fatal("expected error for multi-segment Name")
	}
}
