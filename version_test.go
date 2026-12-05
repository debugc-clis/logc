package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
	"time"
)

func TestVersionLabel(t *testing.T) {
	const revision = "a85fc0a319cc21fef769709c7a16fa3de9ab2c62"
	const pseudo = "v0.0.0-20261203091413-a85fc0a319cc"
	tests := []struct {
		name  string
		label string
		info  *debug.BuildInfo
		want  string
	}{
		{name: "nil metadata", label: "dev", want: "dev"},
		{name: "empty label and nil metadata", want: "dev"},
		{name: "empty metadata", info: &debug.BuildInfo{}, want: "dev"},
		{name: "development module", info: &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}, want: "dev"},
		{name: "module tag", label: "dev", info: &debug.BuildInfo{Main: debug.Module{Version: "v1.2.3"}}, want: "v1.2.3"},
		{name: "module pseudo version", info: &debug.BuildInfo{Main: debug.Module{Version: pseudo}}, want: pseudo},
		{name: "dependency is not main", info: &debug.BuildInfo{Deps: []*debug.Module{{Version: "v9.9.9"}}}, want: "dev"},
		{name: "replacement is not main version", info: &debug.BuildInfo{Main: debug.Module{Replace: &debug.Module{Version: "v9.9.9"}}}, want: "dev"},
		{name: "explicit label without metadata", label: "custom build", want: "custom build"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := versionLabel(test.label, test.info); got != test.want {
				t.Fatalf("versionLabel() = %q, want %q", got, test.want)
			}
		})
	}
	for _, test := range []struct {
		name     string
		label    string
		module   string
		revision string
		modified string
		want     string
	}{
		{name: "clean revision", revision: revision, modified: "false", want: "dev-a85fc0a319cc"},
		{name: "dirty revision", label: "dev", module: "(devel)", revision: revision, modified: "true", want: "dev-a85fc0a319cc-dirty"},
		{name: "unknown modified", revision: revision, want: "dev-a85fc0a319cc"},
		{name: "invalid modified", revision: revision, modified: "TRUE", want: "dev-a85fc0a319cc"},
		{name: "module beats dirty revision", module: pseudo, revision: revision, modified: "true", want: pseudo},
		{name: "explicit beats module and dirty revision", label: "v2.0.0-custom", module: pseudo, revision: revision, modified: "true", want: "v2.0.0-custom"},
		{name: "explicit development label unchanged", label: "dev-local", revision: revision, modified: "true", want: "dev-local"},
		{name: "missing revision dirty", modified: "true", want: "dev"},
		{name: "short revision", revision: "a85fc0a319cc", want: "dev"},
		{name: "truncated hash", revision: revision[:39], want: "dev"},
		{name: "oversized hash", revision: revision + "0", want: "dev"},
		{name: "nonhex suffix", revision: revision[:39] + "z", want: "dev"},
		{name: "control suffix", revision: revision[:39] + "\n", modified: "true", want: "dev"},
		{name: "terminal escape", revision: "\x1b[31m" + revision[5:], want: "dev"},
		{name: "unicode hex lookalike", revision: "ａ" + revision[3:], want: "dev"},
		{name: "uppercase hash", revision: strings.ToUpper(revision), want: "dev-A85FC0A319CC"},
		{name: "sha256 hash", revision: revision + "0123456789abcdef01234567", want: "dev-a85fc0a319cc"},
	} {
		t.Run(test.name, func(t *testing.T) {
			info := &debug.BuildInfo{
				Main: debug.Module{Version: test.module},
				Settings: []debug.BuildSetting{
					{Key: "vcs", Value: "git"},
					{Key: "vcs.revision", Value: test.revision},
					{Key: "vcs.modified", Value: test.modified},
				},
			}
			if got := versionLabel(test.label, info); got != test.want {
				t.Fatalf("versionLabel() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestVersionMalformedModuleFallback(t *testing.T) {
	valid := []string{"v0", "v1.2", "v1.2.3", "v2.0.0+incompatible", "v1.2.3-rc.0", "v1.2.3-0alpha.1+001.meta", "v0.0.0-20261203091413-a85fc0a319cc"}
	invalid := []string{"not-a-version", "(devel)", "1.2.3", "v01.2.3", "v1.02.3", "v1.2.03", "v1-rc", "v1.2+meta", "v1.2.3-01", "v1.2.3-rc.01", "v1.2.3-", "v1.2.3+", "v1.2.3+foo+bar", "v1.2.3-alpha..1", "v1.2.3\n", "v1.2.3\rforged", "v1.2.3\x1b[31m", "v1.2.3\x00", "v1.2.3-β"}
	for _, module := range valid {
		t.Run("valid/"+module, func(t *testing.T) {
			info := &debug.BuildInfo{Main: debug.Module{Version: module}}
			if got := versionLabel("dev", info); got != module {
				t.Fatalf("valid module %q: got %q", module, got)
			}
		})
	}
	for _, module := range invalid {
		t.Run("invalid/"+module, func(t *testing.T) {
			info := &debug.BuildInfo{Main: debug.Module{Version: module}}
			if got := versionLabel("dev", info); got != "dev" {
				t.Fatalf("invalid module %q: got %q", module, got)
			}
			info.Settings = []debug.BuildSetting{{Key: "vcs.revision", Value: strings.Repeat("a", 40)}, {Key: "vcs.modified", Value: "true"}}
			if got := versionLabel("dev", info); got != "dev-aaaaaaaaaaaa-dirty" {
				t.Fatalf("invalid module did not fall back to VCS: %q", got)
			}
			if got := versionLabel("custom build", info); got != "custom build" {
				t.Fatalf("custom label priority changed: %q", got)
			}
		})
	}
}

func TestVersionAliasesIgnoreConfig(t *testing.T) {
	directory := t.TempDir()
	binary := filepath.Join(directory, "logc")
	buildContext, cancelBuild := context.WithTimeout(context.Background(), time.Minute)
	defer cancelBuild()
	if output, err := exec.CommandContext(buildContext, "go", "build", "-buildvcs=false", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	config := filepath.Join(directory, "invalid.conf")
	if err := os.WriteFile(config, []byte("lines=not-a-number\n"), 0600); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (string, string, error) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		command := exec.CommandContext(ctx, binary, args...)
		command.Env = append(os.Environ(), "LOGC_CONFIG="+config)
		var stdout, stderr bytes.Buffer
		command.Stdout, command.Stderr = &stdout, &stderr
		err := command.Run()
		return stdout.String(), stderr.String(), err
	}
	stdout, stderr, err := run("--unknown-option")
	if err == nil || stdout != "" || !strings.Contains(stderr, "lines") {
		t.Fatalf("invalid config did not fail normally: stdout=%q stderr=%q err=%v", stdout, stderr, err)
	}
	for _, alias := range []string{"version", "--version", "-version"} {
		t.Run(alias, func(t *testing.T) {
			stdout, stderr, err := run(alias, "--unknown-option")
			want := fmt.Sprintf("logc dev (%s/%s)\n", runtime.GOOS, runtime.GOARCH)
			if err != nil || stdout != want || stderr != "" {
				t.Fatalf("stdout=%q stderr=%q err=%v; want stdout=%q", stdout, stderr, err, want)
			}
		})
	}
}
