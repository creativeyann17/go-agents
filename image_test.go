package agents

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

// Tools required in every sandbox image (quest baseline).
var mandatoryTools = []string{
	"ca-certificates",
	"curl",
	"wget",
	"git",
	"jq",
	"ripgrep",
	"less",
	"unzip",
	"tar",
	"procps",
	"python3",
}

func TestDefaultImageTags(t *testing.T) {
	cases := []struct {
		agent Agent
		want  string
	}{
		{AgentClaude, "go-agents/claude:local"},
		{AgentGrok, "go-agents/grok:local"},
	}
	for _, c := range cases {
		if got := DefaultImage(c.agent); got != c.want {
			t.Errorf("DefaultImage(%q) = %q, want %q", c.agent, got, c.want)
		}
		if got := c.agent.DefaultImage(); got != c.want {
			t.Errorf("%s.DefaultImage() = %q, want %q", c.agent, got, c.want)
		}
	}
}

func TestDockerfileEmbedPath(t *testing.T) {
	if got := DockerfileEmbedPath(AgentClaude); got != "docker/claude.Dockerfile" {
		t.Fatalf("claude path = %q", got)
	}
	if got := DockerfileEmbedPath(AgentGrok); got != "docker/grok.Dockerfile" {
		t.Fatalf("grok path = %q", got)
	}
}

func TestEmbeddedDockerfilesIntegrity(t *testing.T) {
	for _, agent := range AllAgents {
		t.Run(agent.String(), func(t *testing.T) {
			b, err := EmbeddedDockerfile(agent)
			if err != nil {
				t.Fatal(err)
			}
			if len(b) == 0 {
				t.Fatal("empty dockerfile")
			}
			text := string(b)

			// Embed path must match agent id in the FS layout.
			entries, err := dockerfiles.ReadDir("docker")
			if err != nil {
				t.Fatal(err)
			}
			wantName := agent.String() + ".Dockerfile"
			found := false
			for _, e := range entries {
				if e.Name() == wantName {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("embed FS missing docker/%s", wantName)
			}

			for _, tool := range mandatoryTools {
				if !strings.Contains(text, tool) {
					t.Errorf("dockerfile missing mandatory tool %q", tool)
				}
			}

			if !strings.Contains(text, "useradd") || !strings.Contains(text, "agent") {
				t.Error("dockerfile must create agent user")
			}
			if !strings.Contains(text, "WORKDIR /workspace") {
				t.Error("dockerfile must set WORKDIR /workspace")
			}
			// Runtime uses --user <host-uid>; baked agent uid never matches.
			// HOME (/home/agent) must be world-writable or ConfigModeMemory EACCES.
			if !strings.Contains(text, "chmod") || !strings.Contains(text, "0777") {
				t.Error("dockerfile must chmod 0777 /home/agent for host-uid writes")
			}
			if !strings.Contains(text, "/home/agent") {
				t.Error("dockerfile must reference /home/agent")
			}

			switch agent {
			case AgentClaude:
				if !strings.Contains(text, "@anthropic-ai/claude-code") {
					t.Error("claude image must install claude-code")
				}
				if !strings.Contains(text, "FROM node:") {
					t.Error("claude image should be based on node")
				}
			case AgentGrok:
				if !strings.Contains(text, "x.ai/cli/install.sh") {
					t.Error("grok image must install CLI via official install script")
				}
				// Official install path (under config dir) + stable path outside
				// the Local/Custom bind mount used as ContainerBinary.
				if !strings.Contains(text, "/home/agent/.grok/bin/grok") {
					t.Error("grok image must install via official ~/.grok/bin/grok path")
				}
				if !strings.Contains(text, "/usr/local/bin/grok") {
					t.Error("grok image must copy binary to /usr/local/bin/grok (outside config mount)")
				}
				if !strings.Contains(text, "FROM debian:") {
					t.Error("grok image should be based on debian")
				}
			}
		})
	}
}

func TestEmbeddedDockerfileInvalidAgent(t *testing.T) {
	_, err := EmbeddedDockerfile(Agent("codex"))
	if err == nil || !strings.Contains(err.Error(), "invalid agent") {
		t.Fatalf("want invalid agent error, got %v", err)
	}
}

func TestBuildImageArgs(t *testing.T) {
	got := BuildImageArgs("go-agents/claude:local", "/tmp/x/claude.Dockerfile", "/tmp/x", false)
	want := []string{
		"build", "-t", "go-agents/claude:local",
		"-f", "/tmp/x/claude.Dockerfile",
		"/tmp/x",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}

	got = BuildImageArgs("go-agents/grok:local", "/tmp/g.Dockerfile", "/tmp", true)
	want = []string{
		"build", "-t", "go-agents/grok:local",
		"-f", "/tmp/g.Dockerfile",
		"--no-cache",
		"/tmp",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("no-cache: got %v want %v", got, want)
	}
}

func TestBuildImageInvalidAgent(t *testing.T) {
	err := BuildImage(context.Background(), Agent("nope"), BuildImageOptions{})
	if err == nil || !strings.Contains(err.Error(), "invalid agent") {
		t.Fatalf("want invalid agent, got %v", err)
	}
}

func TestEnsureImageInvalidAgent(t *testing.T) {
	err := EnsureImage(context.Background(), Agent("nope"), BuildImageOptions{})
	if err == nil || !strings.Contains(err.Error(), "invalid agent") {
		t.Fatalf("want invalid agent, got %v", err)
	}
}

func TestEnsureRunImageCustomMissing(t *testing.T) {
	// Without docker this still fails at ImageExists / LookPath path —
	// we only assert that a non-default tag is not silently accepted
	// as "build me": when docker is available and image is missing,
	// ensureRunImage must not build a custom tag from our Dockerfile
	// unless it equals DefaultImage. Pure path: compare tag gate.
	agent := AgentClaude
	custom := "registry.example/claude:prod"
	if custom == DefaultImage(agent) {
		t.Fatal("test fixture must not equal default image")
	}
	// Gate logic unit-tested via behaviour of ensureRunImage when docker
	// is present: if docker missing, both paths error. If docker present
	// and image absent, custom returns not-found (not a successful build).
	cli := ResolveDockerCLI("")
	if DockerAvailable() != nil {
		err := ensureRunImage(context.Background(), agent, custom, cli)
		if err == nil {
			t.Fatal("expected error when docker missing or image missing")
		}
		return
	}
	// docker available: invent a tag that almost certainly is not local
	err := ensureRunImage(context.Background(), agent, "go-agents/definitely-not-built-"+agent.String()+":test-missing", cli)
	if err == nil {
		t.Fatal("expected missing custom image error")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Fatalf("want not-found style error, got %v", err)
	}
}

func TestResolveDockerCLI(t *testing.T) {
	t.Setenv("DOCKER_BIN", "")
	if got := ResolveDockerCLI(""); got != "docker" {
		t.Fatalf("default: %q", got)
	}
	if got := ResolveDockerCLI("  /usr/local/bin/docker  "); got != "/usr/local/bin/docker" {
		t.Fatalf("override: %q", got)
	}
	t.Setenv("DOCKER_BIN", "/opt/bin/docker")
	if got := ResolveDockerCLI(""); got != "/opt/bin/docker" {
		t.Fatalf("env: %q", got)
	}
	if got := ResolveDockerCLI("explicit"); got != "explicit" {
		t.Fatalf("override beats env: %q", got)
	}
}
