package agents

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestBuildRunArgsLocal(t *testing.T) {
	got := BuildRunArgs(RunArgs{
		Image:            "go-agents/claude:local",
		ContainerName:    "sandboxed-claude-quest1",
		UID:              1000,
		GID:              1000,
		WorkDir:          "/home/user/repo",
		PrimaryHost:      "/home/user/.claude",
		PrimaryContainer: "/home/agent/.claude",
		CLIBinary:        "claude",
		CLIArgs:          []string{"--model", "claude-sonnet-5", "-p", "fix the bug"},
	})
	want := []string{
		"run", "--rm",
		"--name", "sandboxed-claude-quest1",
		"--user", "1000:1000",
		"-e", "HOME=/home/agent",
		"-v", "/home/user/repo:/workspace",
		"-w", "/workspace",
		"-v", "/home/user/.claude:/home/agent/.claude",
		"go-agents/claude:local", "claude",
		"--model", "claude-sonnet-5", "-p", "fix the bug",
	}
	assertArgs(t, got, want)
}

func TestBuildRunArgsInteractive(t *testing.T) {
	got := BuildRunArgs(RunArgs{
		Image:         "go-agents/claude:local",
		ContainerName: "sandboxed-claude-tty",
		UID:           1000,
		GID:           1000,
		WorkDir:       "/tmp/w",
		Interactive:   true,
		CLIBinary:     "/bin/bash",
	})
	want := []string{
		"run", "--rm",
		"-i", "-t",
		"--name", "sandboxed-claude-tty",
		"--user", "1000:1000",
		"-e", "HOME=/home/agent",
		"-v", "/tmp/w:/workspace",
		"-w", "/workspace",
		"go-agents/claude:local", "/bin/bash",
	}
	assertArgs(t, got, want)
}

func TestBuildRunArgsExtras(t *testing.T) {
	got := BuildRunArgs(RunArgs{
		Image:            "go-agents/claude:local",
		ContainerName:    "sandboxed-claude-x",
		UID:              1000,
		GID:              1000,
		WorkDir:          "/home/user/repo",
		PrimaryHost:      "/home/user/.claude",
		PrimaryContainer: "/home/agent/.claude",
		ExtraHostPaths:   []string{"/home/user/.claude.json", "/home/user/.ssh", "/home/user/.gitconfig"},
		CLIBinary:        "claude",
		CLIArgs:          []string{"-p", "fix the bug"},
	})
	want := []string{
		"run", "--rm",
		"--name", "sandboxed-claude-x",
		"--user", "1000:1000",
		"-e", "HOME=/home/agent",
		"-v", "/home/user/repo:/workspace",
		"-w", "/workspace",
		"-v", "/home/user/.claude:/home/agent/.claude",
		"-v", "/home/user/.claude.json:/home/agent/.claude.json",
		"-v", "/home/user/.ssh:/home/agent/.ssh",
		"-v", "/home/user/.gitconfig:/home/agent/.gitconfig",
		"go-agents/claude:local", "claude",
		"-p", "fix the bug",
	}
	assertArgs(t, got, want)
}

func TestBuildRunArgsMemoryMode(t *testing.T) {
	// No primary config mount — image-baked / in-container only.
	got := BuildRunArgs(RunArgs{
		Image:         "go-agents/claude:local",
		ContainerName: "sandboxed-claude-mem",
		UID:           1000,
		GID:           1000,
		WorkDir:       "/tmp/work",
		CLIBinary:     "claude",
		CLIArgs:       []string{"-p", "hi"},
	})
	want := []string{
		"run", "--rm",
		"--name", "sandboxed-claude-mem",
		"--user", "1000:1000",
		"-e", "HOME=/home/agent",
		"-v", "/tmp/work:/workspace",
		"-w", "/workspace",
		"go-agents/claude:local", "claude",
		"-p", "hi",
	}
	assertArgs(t, got, want)
	for _, a := range got {
		if strings.Contains(a, ".claude") || strings.Contains(a, ".grok") {
			t.Fatalf("memory mode must not mount agent config, got arg %q in %v", a, got)
		}
	}
}

func TestBuildRunArgsGrokBinary(t *testing.T) {
	got := BuildRunArgs(RunArgs{
		Image:            "go-agents/grok:local",
		ContainerName:    "sandboxed-grok-1",
		UID:              1000,
		GID:              1000,
		WorkDir:          "/tmp/work",
		PrimaryHost:      "/home/user/.grok",
		PrimaryContainer: "/home/agent/.grok",
		CLIBinary:        "/usr/local/bin/grok",
		CLIArgs:          []string{"--model", "grok-3", "-p", "hi"},
	})
	// Binary lives outside the config mount so Local/Custom binds cannot hide it.
	binIdx := indexOf(got, "go-agents/grok:local")
	if binIdx < 0 || binIdx+1 >= len(got) || got[binIdx+1] != "/usr/local/bin/grok" {
		t.Fatalf("expected binary right after image, got %v", got)
	}
}

func TestBuildRunArgsLimits(t *testing.T) {
	tests := []struct {
		name   string
		memory string
		cpus   string
		want   []string // subsequence that must appear in order after --user
	}{
		{
			name:   "memory only",
			memory: "2g",
			want:   []string{"--memory", "2g"},
		},
		{
			name: "cpus only",
			cpus: "2",
			want: []string{"--cpus", "2"},
		},
		{
			name:   "both",
			memory: "512m",
			cpus:   "1.5",
			want:   []string{"--memory", "512m", "--cpus", "1.5"},
		},
		{
			name:   "whitespace stripped as present",
			memory: " 4g ",
			want:   []string{"--memory", "4g"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildRunArgs(RunArgs{
				Image:            "go-agents/claude:local",
				ContainerName:    "sandboxed-claude-lim",
				UID:              1000,
				GID:              1000,
				WorkDir:          "/tmp/w",
				PrimaryHost:      "/tmp/cfg",
				PrimaryContainer: "/home/agent/.claude",
				Memory:           tt.memory,
				CPUs:             tt.cpus,
				CLIBinary:        "claude",
			})
			// Limits sit after --user and before -e HOME.
			userIdx := indexOf(got, "--user")
			homeIdx := indexOf(got, "-e")
			if userIdx < 0 || homeIdx < 0 || homeIdx <= userIdx {
				t.Fatalf("unexpected arg shape: %v", got)
			}
			segment := got[userIdx+2 : homeIdx] // skip --user and its value
			if tt.memory == "" && tt.cpus == "" {
				if len(segment) != 0 {
					t.Fatalf("expected no limits, got %v", segment)
				}
				return
			}
			// Normalize memory trim in expected
			want := tt.want
			if strings.TrimSpace(tt.memory) != "" && strings.TrimSpace(tt.memory) != tt.memory {
				want = []string{"--memory", strings.TrimSpace(tt.memory)}
			}
			if !reflect.DeepEqual(segment, want) {
				t.Fatalf("limit segment = %v, want %v (full %v)", segment, want, got)
			}
		})
	}
}

func TestDuplicateMountTarget(t *testing.T) {
	// Primary vs duplicate extra (the classic grok double-mount bug).
	target, a, b := duplicateMountTarget("~/.grok", "/home/agent/.grok", []string{"~/.grok"}, ContainerHome)
	if target == "" {
		t.Fatal("expected collision between primary and duplicate extra")
	}
	if target != "/home/agent/.grok" || a != "~/.grok" || b != "~/.grok" {
		t.Fatalf("duplicateMountTarget = (%q, %q, %q), want (/home/agent/.grok, ~/.grok, ~/.grok)", target, a, b)
	}

	// Two extras sharing a basename.
	target, a, b = duplicateMountTarget(
		"~/.claude", "/home/agent/.claude",
		[]string{"~/work/.gitconfig", "~/personal/.gitconfig"},
		ContainerHome,
	)
	if target != "/home/agent/.gitconfig" {
		t.Fatalf("expected extras basename collision, got target=%q a=%q b=%q", target, a, b)
	}

	// No collision.
	if target, _, _ := duplicateMountTarget("~/.claude", "/home/agent/.claude", []string{"~/.claude.json"}, ContainerHome); target != "" {
		t.Fatalf("expected no collision, got target=%q", target)
	}

	// Memory mode (no primary): extras still checked against each other.
	target, _, _ = duplicateMountTarget("", "/home/agent/.claude", []string{"~/a/.ssh", "~/b/.ssh"}, ContainerHome)
	if target != "/home/agent/.ssh" {
		t.Fatalf("memory-mode extra collision: got %q", target)
	}
	if target, _, _ := duplicateMountTarget("", "/home/agent/.claude", []string{"~/a/.ssh"}, ContainerHome); target != "" {
		t.Fatalf("single extra must not collide, got %q", target)
	}

	// A different containerHome (local mode mirroring the real host
	// home) changes the target string but the collision logic is the same.
	target, a, b = duplicateMountTarget("/home/yann/.claude", "/home/yann/.claude", []string{"/home/yann/.claude"}, "/home/yann")
	if target != "/home/yann/.claude" || a != "/home/yann/.claude" || b != "/home/yann/.claude" {
		t.Fatalf("custom containerHome collision = (%q, %q, %q)", target, a, b)
	}
}

func TestPrepareConfigModes(t *testing.T) {
	dataRoot := t.TempDir()
	home := "/home/user"
	work := "/home/user/repo"

	tests := []struct {
		name            string
		opts            Options
		wantPrimary     string // empty = no -v for config
		wantContainer   string
		wantNamePrefix  string
		wantImage       string
		wantBinary      string
		wantErrContains string
		checkArgs       func(t *testing.T, args []string)
	}{
		{
			name: "local default expands home",
			opts: Options{
				Agent:   AgentClaude,
				Config:  Config{Mode: ConfigModeLocal},
				WorkDir: work,
				Home:    home,
				Name:    "run1",
				Model:   "claude-sonnet-5",
				Prompt:  "fix",
			}.withUser(1000, 1000),
			wantPrimary: "/home/user/.claude",
			// Local mode mirrors the real host home, not the fixed
			// image convention — see effectiveContainerHome.
			wantContainer:  "/home/user/.claude",
			wantNamePrefix: "sandboxed-claude-run1",
			wantImage:      "go-agents/claude:local",
			wantBinary:     "claude",
		},
		{
			name: "local custom host path",
			opts: Options{
				Agent:   AgentClaude,
				Config:  Config{Mode: ConfigModeLocal, HostPath: "/opt/claude-cfg"},
				WorkDir: work,
				Home:    home,
				Name:    "local-override",
			}.withUser(1000, 1000),
			wantPrimary:    "/opt/claude-cfg",
			wantContainer:  "/home/user/.claude",
			wantNamePrefix: "sandboxed-claude-local-override",
			wantImage:      "go-agents/claude:local",
			wantBinary:     "claude",
		},
		{
			name: "memory no primary mount",
			opts: Options{
				Agent:   AgentGrok,
				Config:  Config{Mode: ConfigModeMemory},
				WorkDir: work,
				Home:    home,
				Name:    "hermetic",
				Model:   "grok-3",
				Prompt:  "hi",
			}.withUser(1000, 1000),
			wantPrimary:    "",
			wantNamePrefix: "sandboxed-grok-hermetic",
			wantImage:      "go-agents/grok:local",
			wantBinary:     "/usr/local/bin/grok",
			checkArgs: func(t *testing.T, args []string) {
				t.Helper()
				for _, a := range args {
					if strings.HasPrefix(a, "/home/user/.grok:") || strings.Contains(a, ":/home/agent/.grok") {
						// bare image/binary path is fine; host bind is not
						if strings.Contains(a, ":") && !strings.HasPrefix(a, "go-agents/") {
							t.Fatalf("memory mode leaked config mount %q", a)
						}
					}
				}
				// Explicit: no -v entry ending with :/home/agent/.grok
				for i := 0; i < len(args)-1; i++ {
					if args[i] == "-v" && strings.HasSuffix(args[i+1], ":/home/agent/.grok") {
						t.Fatalf("memory mode must not primary-mount, got %v", args)
					}
				}
			},
		},
		{
			name: "custom named under dataRoot",
			opts: Options{
				Agent:    AgentClaude,
				Config:   Config{Mode: ConfigModeCustom, Name: "profile-a"},
				WorkDir:  work,
				Home:     home,
				DataRoot: dataRoot,
				Name:     "custom-run",
			}.withUser(1000, 1000),
			wantPrimary:    filepath.Join(dataRoot, "configs", "claude", "profile-a"),
			wantContainer:  "/home/agent/.claude",
			wantNamePrefix: "sandboxed-claude-custom-run",
			wantImage:      "go-agents/claude:local",
			wantBinary:     "claude",
			checkArgs: func(t *testing.T, args []string) {
				t.Helper()
				p := filepath.Join(dataRoot, "configs", "claude", "profile-a")
				fi, err := os.Stat(p)
				if err != nil || !fi.IsDir() {
					t.Fatalf("custom config dir not created at %s: %v", p, err)
				}
			},
		},
		{
			name: "custom HostPath override",
			opts: Options{
				Agent:   AgentGrok,
				Config:  Config{Mode: ConfigModeCustom, HostPath: "~/alt-grok"},
				WorkDir: work,
				Home:    home,
				Name:    "alt",
			}.withUser(1000, 1000),
			wantPrimary:    "/home/user/alt-grok",
			wantContainer:  "/home/agent/.grok",
			wantNamePrefix: "sandboxed-grok-alt",
			wantImage:      "go-agents/grok:local",
			wantBinary:     "/usr/local/bin/grok",
		},
		{
			name: "limits + naming + model in one prepare",
			opts: Options{
				Agent:   AgentClaude,
				Config:  Config{Mode: ConfigModeLocal, HostPath: "/cfg"},
				WorkDir: work,
				Home:    home,
				Name:    "limited",
				Memory:  "2g",
				CPUs:    "2",
				Model:   "claude-sonnet-5",
				Prompt:  "go",
			}.withUser(1000, 1000),
			wantPrimary:    "/cfg",
			wantContainer:  "/home/user/.claude",
			wantNamePrefix: "sandboxed-claude-limited",
			wantImage:      "go-agents/claude:local",
			wantBinary:     "claude",
			checkArgs: func(t *testing.T, args []string) {
				t.Helper()
				assertContainsSeq(t, args, "--memory", "2g", "--cpus", "2")
				assertContainsSeq(t, args, "--model", "claude-sonnet-5", "-p", "go")
			},
		},
		{
			name: "duplicate mount rejected",
			opts: Options{
				Agent: AgentClaude,
				Config: Config{
					Mode:           ConfigModeLocal,
					HostPath:       "/home/user/.claude",
					ExtraHostPaths: []string{"/home/user/.claude"},
				},
				WorkDir: work,
				Home:    home,
				Name:    "dup",
			}.withUser(1000, 1000),
			wantErrContains: "both mount to",
		},
		{
			name: "extra basename collision rejected",
			opts: Options{
				Agent: AgentClaude,
				Config: Config{
					Mode:           ConfigModeLocal,
					HostPath:       "/home/user/.claude",
					ExtraHostPaths: []string{"/a/.gitconfig", "/b/.gitconfig"},
				},
				WorkDir: work,
				Home:    home,
				Name:    "dup2",
			}.withUser(1000, 1000),
			wantErrContains: "both mount to",
		},
		{
			name: "empty workdir rejected",
			opts: Options{
				Agent:  AgentClaude,
				Config: Config{Mode: ConfigModeMemory},
				Name:   "x",
			},
			wantErrContains: "WorkDir",
		},
		{
			name: "invalid agent rejected",
			opts: Options{
				Agent:   Agent("nope"),
				Config:  Config{Mode: ConfigModeMemory},
				WorkDir: work,
				Name:    "x",
			},
			wantErrContains: "invalid agent",
		},
		{
			name: "image override",
			opts: Options{
				Agent:   AgentClaude,
				Config:  Config{Mode: ConfigModeMemory},
				WorkDir: work,
				Home:    home,
				Name:    "img",
				Image:   "custom/claude:dev",
			}.withUser(1000, 1000),
			wantPrimary:    "",
			wantNamePrefix: "sandboxed-claude-img",
			wantImage:      "custom/claude:dev",
			wantBinary:     "claude",
		},
		{
			name: "skip permissions only for claude",
			opts: Options{
				Agent:           AgentClaude,
				Config:          Config{Mode: ConfigModeMemory},
				WorkDir:         work,
				Home:            home,
				Name:            "skip",
				SkipPermissions: true,
				Prompt:          "x",
			}.withUser(1000, 1000),
			wantNamePrefix: "sandboxed-claude-skip",
			wantImage:      "go-agents/claude:local",
			wantBinary:     "claude",
			checkArgs: func(t *testing.T, args []string) {
				t.Helper()
				assertContainsSeq(t, args, "--dangerously-skip-permissions", "-p", "x")
			},
		},
		{
			name: "skip permissions ignored for grok",
			opts: Options{
				Agent:           AgentGrok,
				Config:          Config{Mode: ConfigModeMemory},
				WorkDir:         work,
				Home:            home,
				Name:            "skipg",
				SkipPermissions: true,
				Prompt:          "x",
			}.withUser(1000, 1000),
			wantNamePrefix: "sandboxed-grok-skipg",
			wantImage:      "go-agents/grok:local",
			wantBinary:     "/usr/local/bin/grok",
			checkArgs: func(t *testing.T, args []string) {
				t.Helper()
				for _, a := range args {
					if a == "--dangerously-skip-permissions" {
						t.Fatal("grok must not receive skip-permissions flag")
					}
				}
			},
		},
		{
			name: "CLIArgs override model/prompt",
			opts: Options{
				Agent:   AgentClaude,
				Config:  Config{Mode: ConfigModeMemory},
				WorkDir: work,
				Home:    home,
				Name:    "raw",
				Model:   "ignored",
				Prompt:  "ignored",
				CLIArgs: []string{"--foo", "bar"},
			}.withUser(1000, 1000),
			wantNamePrefix: "sandboxed-claude-raw",
			wantImage:      "go-agents/claude:local",
			wantBinary:     "claude",
			checkArgs: func(t *testing.T, args []string) {
				t.Helper()
				assertContainsSeq(t, args, "--foo", "bar")
				for _, a := range args {
					if a == "ignored" || a == "--model" {
						t.Fatalf("CLIArgs should replace model/prompt, got %v", args)
					}
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args, name, err := Prepare(tt.opts)
			if tt.wantErrContains != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got args=%v name=%s", tt.wantErrContains, args, name)
				}
				if !strings.Contains(err.Error(), tt.wantErrContains) {
					t.Fatalf("error %q does not contain %q", err.Error(), tt.wantErrContains)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if name != tt.wantNamePrefix {
				t.Fatalf("container name = %q, want %q", name, tt.wantNamePrefix)
			}
			if tt.wantImage != "" {
				if idx := indexOf(args, tt.wantImage); idx < 0 {
					t.Fatalf("image %q not in args %v", tt.wantImage, args)
				}
			}
			if tt.wantBinary != "" {
				if idx := indexOf(args, tt.wantBinary); idx < 0 {
					t.Fatalf("binary %q not in args %v", tt.wantBinary, args)
				}
			}
			if tt.wantPrimary != "" {
				mount := tt.wantPrimary + ":" + tt.wantContainer
				if idx := indexOf(args, mount); idx < 0 {
					t.Fatalf("primary mount %q not in args %v", mount, args)
				}
			} else if tt.wantErrContains == "" && tt.opts.Config.Mode == ConfigModeMemory {
				for i := 0; i < len(args)-1; i++ {
					if args[i] == "-v" && strings.Contains(args[i+1], ":/home/agent/.claude") {
						t.Fatalf("unexpected claude config mount in memory mode: %v", args)
					}
					if args[i] == "-v" && strings.HasSuffix(args[i+1], ":/home/agent/.grok") {
						t.Fatalf("unexpected grok config mount in memory mode: %v", args)
					}
				}
			}
			if tt.checkArgs != nil {
				tt.checkArgs(t, args)
			}
		})
	}
}

func TestPrepareAutoMountsCompanionFileWhenPresent(t *testing.T) {
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".claude.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	args, _, err := Prepare(Options{
		Agent:   AgentClaude,
		Config:  Config{Mode: ConfigModeLocal},
		WorkDir: filepath.Join(home, "repo"),
		Home:    home,
		Name:    "companion",
	}.withUser(1000, 1000))
	if err != nil {
		t.Fatal(err)
	}
	// Local mode's container home mirrors the real host home now, so
	// source and target are the same path (identity mirroring).
	want := filepath.Join(home, ".claude.json") + ":" + filepath.Join(home, ".claude.json")
	if indexOf(args, want) < 0 {
		t.Fatalf("expected auto-mounted companion file %q in args %v", want, args)
	}
}

func TestPrepareSkipsCompanionFileWhenAbsent(t *testing.T) {
	home := t.TempDir() // no .claude.json written
	args, _, err := Prepare(Options{
		Agent:   AgentClaude,
		Config:  Config{Mode: ConfigModeLocal},
		WorkDir: filepath.Join(home, "repo"),
		Home:    home,
		Name:    "no-companion",
	}.withUser(1000, 1000))
	if err != nil {
		t.Fatal(err)
	}
	suffix := ".claude.json:" + filepath.Join(home, ".claude.json")
	for _, a := range args {
		if strings.HasSuffix(a, suffix) {
			t.Fatalf("should not mount a nonexistent companion file, got %v", args)
		}
	}
}

func TestPrepareSkipsCompanionFileWhenAlreadyExplicit(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, ".claude.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Caller already lists a same-basename file from a different host
	// path — must not ALSO auto-mount the real ~/.claude.json (would
	// collide on the container target and fail with duplicateMountTarget).
	explicit := filepath.Join(t.TempDir(), ".claude.json")
	if err := os.WriteFile(explicit, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	args, _, err := Prepare(Options{
		Agent:   AgentClaude,
		Config:  Config{Mode: ConfigModeLocal, ExtraHostPaths: []string{explicit}},
		WorkDir: filepath.Join(home, "repo"),
		Home:    home,
		Name:    "explicit-companion",
	}.withUser(1000, 1000))
	if err != nil {
		t.Fatal(err)
	}
	containerTarget := filepath.Join(home, ".claude.json")
	want := explicit + ":" + containerTarget
	if indexOf(args, want) < 0 {
		t.Fatalf("expected the explicit companion mount %q in args %v", want, args)
	}
	auto := filepath.Join(home, ".claude.json") + ":" + containerTarget
	if indexOf(args, auto) >= 0 {
		t.Fatalf("should not also auto-mount the real companion file once caller listed one explicitly, got %v", args)
	}
}

func TestPrepareDoesNotAutoMountCompanionForCustomOrMemory(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, ".claude.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	dataRoot := t.TempDir()

	for _, mode := range []ConfigMode{ConfigModeCustom, ConfigModeMemory} {
		t.Run(string(mode), func(t *testing.T) {
			args, _, err := Prepare(Options{
				Agent:    AgentClaude,
				Config:   Config{Mode: mode, Name: "profile"},
				WorkDir:  filepath.Join(home, "repo"),
				Home:     home,
				DataRoot: dataRoot,
				Name:     "no-auto-" + string(mode),
			}.withUser(1000, 1000))
			if err != nil {
				t.Fatal(err)
			}
			for _, a := range args {
				if strings.HasSuffix(a, ".claude.json:/home/agent/.claude.json") {
					t.Fatalf("%s mode must not auto-mount the real ~/.claude.json, got %v", mode, args)
				}
			}
		})
	}
}

func TestPrepareDoesNotAutoMountCompanionForGrok(t *testing.T) {
	home := t.TempDir()
	args, _, err := Prepare(Options{
		Agent:   AgentGrok,
		Config:  Config{Mode: ConfigModeLocal},
		WorkDir: filepath.Join(home, "repo"),
		Home:    home,
		Name:    "grok-no-companion",
	}.withUser(1000, 1000))
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range args {
		if strings.Contains(a, ".json:") {
			t.Fatalf("grok has no companion files, got %v", args)
		}
	}
}

func TestContainerName(t *testing.T) {
	if got := ContainerName(AgentClaude, "abc"); got != "sandboxed-claude-abc" {
		t.Fatalf("got %q", got)
	}
	if got := ContainerName(AgentGrok, "uuid-here"); got != "sandboxed-grok-uuid-here" {
		t.Fatalf("got %q", got)
	}
}

func TestPrepareCommandOverrideAndInteractive(t *testing.T) {
	args, name, err := Prepare(Options{
		Agent:       AgentClaude,
		Config:      Config{Mode: ConfigModeMemory},
		WorkDir:     "/tmp/w",
		Home:        "/home/user",
		Name:        "sh",
		Command:     "/bin/bash",
		CLIArgs:     []string{},
		Interactive: true,
	}.withUser(1000, 1000))
	if err != nil {
		t.Fatal(err)
	}
	if name != "sandboxed-claude-sh" {
		t.Fatalf("name = %q", name)
	}
	assertContainsSeq(t, args, "-i", "-t")
	if idx := indexOf(args, "/bin/bash"); idx < 0 {
		t.Fatalf("expected /bin/bash in %v", args)
	}
	// Agent binary must not appear when Command overrides.
	if idx := indexOf(args, "claude"); idx >= 0 {
		// "claude" might appear only as image tag segment — check as argv token after image
		img := indexOf(args, "go-agents/claude:local")
		if img >= 0 && img+1 < len(args) && args[img+1] == "claude" {
			t.Fatalf("Command override ignored: binary still claude in %v", args)
		}
	}
}

func TestPrepareMintsRandomName(t *testing.T) {
	args, name, err := Prepare(Options{
		Agent:   AgentClaude,
		Config:  Config{Mode: ConfigModeMemory},
		WorkDir: "/tmp/w",
		Home:    "/home/user",
	}.withUser(1, 1))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(name, "sandboxed-claude-") {
		t.Fatalf("name = %q", name)
	}
	suffix := strings.TrimPrefix(name, "sandboxed-claude-")
	if len(suffix) < 8 {
		t.Fatalf("expected random suffix, got %q (args %v)", suffix, args)
	}
	// UUID v4 has hyphens
	if !strings.Contains(suffix, "-") {
		t.Fatalf("expected uuid-like suffix, got %q", suffix)
	}
}

func TestPrepareNameRejectsSlash(t *testing.T) {
	_, _, err := Prepare(Options{
		Agent:   AgentClaude,
		Config:  Config{Mode: ConfigModeMemory},
		WorkDir: "/tmp/w",
		Name:    "a/b",
	})
	if err == nil || !strings.Contains(err.Error(), "path separators") {
		t.Fatalf("expected path separator error, got %v", err)
	}
}

func TestBuildCLIArgs(t *testing.T) {
	got := buildCLIArgs(AgentClaude, "m", "p", true)
	want := []string{"--dangerously-skip-permissions", "--model", "m", "-p", "p"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	got = buildCLIArgs(AgentGrok, "m", "p", true)
	want = []string{"--model", "m", "-p", "p"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("grok skip ignored: got %v want %v", got, want)
	}
	if got := buildCLIArgs(AgentClaude, "", "", false); len(got) != 0 {
		t.Fatalf("empty = %v", got)
	}
}

func assertArgs(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("len %d != %d\ngot  %v\nwant %v", len(got), len(want), got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("[%d] = %q, want %q\ngot  %v\nwant %v", i, got[i], want[i], got, want)
		}
	}
}

func indexOf(ss []string, s string) int {
	for i, x := range ss {
		if x == s {
			return i
		}
	}
	return -1
}

func assertContainsSeq(t *testing.T, args []string, seq ...string) {
	t.Helper()
	for i := 0; i+len(seq) <= len(args); i++ {
		match := true
		for j := range seq {
			if args[i+j] != seq[j] {
				match = false
				break
			}
		}
		if match {
			return
		}
	}
	t.Fatalf("sequence %v not found in %v", seq, args)
}
