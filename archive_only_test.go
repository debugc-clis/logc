package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestArchiveOnlyCLI(t *testing.T) {
	root := t.TempDir()
	binary := filepath.Join(root, "logc")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if output, err := exec.CommandContext(ctx, "go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, output)
	}
	directory := filepath.Join(root, "logs")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	paths := []string{"api.log.1", "api.log.2.gz", "api.log-20261216", "api.log-20261215.gz"}
	before := map[string][]byte{}
	for index, name := range paths {
		path := filepath.Join(directory, name)
		body := fmt.Sprintf("%s ERROR archive-%d\n%s ERROR old-%d\n%s INFO informational-%d\n", now.Format(time.RFC3339), index, now.Add(-48*time.Hour).Format(time.RFC3339), index, now.Format(time.RFC3339), index)
		writeSearchFollowLog(t, path, body)
		if err := os.Chmod(path, 0o400); err != nil {
			t.Fatal(err)
		}
		before[path], _ = os.ReadFile(path)
	}
	config := filepath.Join(root, "config")
	if err := os.WriteFile(config, []byte("default_log_dir=!\ndefault_log_dir="+directory+"\ngroup.service="+directory+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{directory, filepath.Join(directory, "*.log*"), "service"} {
		for _, test := range []struct {
			name              string
			flags             []string
			code              int
			recent, old, info bool
			diagnostic        string
		}{
			{name: "implicit", flags: []string{"ERROR"}, recent: true},
			{name: "match all", flags: []string{"-m", "ERROR", "--all"}, recent: true, old: true},
			{name: "implicit all", flags: []string{"ERROR", "--all"}, recent: true, old: true},
			{name: "time only", flags: []string{"--since", "1h"}, recent: true, info: true},
			{name: "invalid regex", flags: []string{"-m", "["}, code: 2, diagnostic: "invalid regex"},
			{name: "all without query", flags: []string{"--all"}, code: 1, diagnostic: "no log files matched"},
		} {
			t.Run(target+"/"+test.name, func(t *testing.T) {
				if target == "service" && test.name == "all without query" {
					test.code, test.diagnostic = 2, "--all requires a search expression"
				}
				code, output, diagnostics := runArchiveOnlyCLI(t, binary, config, append([]string{target}, test.flags...)...)
				if code != test.code || !strings.Contains(diagnostics, test.diagnostic) {
					t.Fatalf("code=%d want=%d stdout=%q stderr=%q", code, test.code, output, diagnostics)
				}
				for _, check := range []struct {
					marker string
					want   bool
				}{{"ERROR archive-", test.recent}, {"ERROR old-", test.old}, {"INFO informational-", test.info}} {
					want := 0
					if check.want {
						want = len(paths)
					}
					if got := strings.Count(output, check.marker); got != want {
						t.Errorf("%s count=%d want=%d output=%s", check.marker, got, want, output)
					}
				}
			})
		}
	}
	for _, target := range []string{directory, filepath.Join(directory, "*.log*")} {
		for _, filter := range []string{"--category", "--module"} {
			code, output, diagnostics := runArchiveOnlyCLI(t, binary, config, target, "ERROR", "--all", filter, "nonexistent-filter")
			if code != 0 || output != "" {
				t.Fatalf("filter=%s code=%d stdout=%q stderr=%q", filter, code, output, diagnostics)
			}
		}
		code, _, diagnostics := runArchiveOnlyCLI(t, binary, config, target, "ERROR", "--all", "--since", "1h")
		if code != 2 || !strings.Contains(diagnostics, "--all and --since cannot be used together") {
			t.Fatalf("conflicting window code=%d stderr=%q", code, diagnostics)
		}
		for _, flags := range [][]string{nil, {"-f"}, {"ERROR", "--current"}, {"-m", "ERROR", "--exclude", filepath.Join(directory, "*")}} {
			code, output, diagnostics := runArchiveOnlyCLI(t, binary, config, append([]string{target}, flags...)...)
			if code != 1 || output != "" || !strings.Contains(diagnostics, "no log files matched") {
				t.Fatalf("flags=%v code=%d stdout=%q stderr=%q", flags, code, output, diagnostics)
			}
		}
	}
	for _, target := range []string{directory, filepath.Join(directory, "*.log*"), "service"} {
		t.Run("wait cancellation/"+target, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			command := exec.CommandContext(ctx, binary, target, "ERROR", "-f")
			command.Env = append(os.Environ(), "LOGC_CONFIG="+config, "NO_COLOR=1")
			stderr, err := command.StderrPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := command.Start(); err != nil {
				t.Fatal(err)
			}
			ready := false
			scanner := bufio.NewScanner(stderr)
			for scanner.Scan() {
				if strings.Contains(scanner.Text(), "waiting for active log files...") {
					ready = true
					if err := command.Process.Signal(os.Interrupt); err != nil {
						t.Error(err)
					}
				}
			}
			if err := command.Wait(); err != nil || !ready || ctx.Err() != nil {
				t.Fatalf("ready=%t wait=%v deadline=%v", ready, err, ctx.Err())
			}
		})
	}
	for _, args := range [][]string{{"service", "-f"}, {"service", "--all", "-f"}} {
		wantCode, wantDiagnostic := 0, "no active log files to follow"
		if len(args) == 3 {
			wantCode, wantDiagnostic = 2, "--all requires a search expression"
		}
		code, output, diagnostics := runArchiveOnlyCLI(t, binary, config, args...)
		if code != wantCode || output != "" || !strings.Contains(diagnostics, wantDiagnostic) {
			t.Fatalf("bare group args=%v code=%d stdout=%q stderr=%q", args, code, output, diagnostics)
		}
	}
	for _, target := range []string{filepath.Join(directory, paths[0]), filepath.Join(directory, "*.gz"), filepath.Join(directory, "*.log.*"), filepath.Join(directory, "*.log-*")} {
		code, _, diagnostics := runArchiveOnlyCLI(t, binary, config, target, "ERROR", "-f")
		if code != 0 || !strings.Contains(diagnostics, "no active log files to follow") {
			t.Fatalf("target=%s code=%d stderr=%q", target, code, diagnostics)
		}
	}
	code, _, diagnostics := runArchiveOnlyCLI(t, binary, config, "/", "ERROR", "--all")
	if code != 1 || !strings.Contains(diagnostics, "refusing to recursively scan filesystem root") {
		t.Fatalf("root code=%d stderr=%q", code, diagnostics)
	}
	for path, content := range before {
		after, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(content, after) {
			t.Fatalf("fixture changed: %s: %v", path, err)
		}
	}
	bad := filepath.Join(t.TempDir(), "bad.log.1.gz")
	if err := os.WriteFile(bad, []byte("not a gzip header"), 0o400); err != nil {
		t.Fatal(err)
	}
	code, _, diagnostics = runArchiveOnlyCLI(t, binary, config, filepath.Dir(bad), "ERROR", "-f")
	if code != 1 || !strings.Contains(diagnostics, "live follow not started") {
		t.Fatalf("read failure code=%d stderr=%q", code, diagnostics)
	}
}

func TestArchiveOnlyFollowDiscovery(t *testing.T) {
	for _, scope := range []string{"directory", "historical directory name", "glob", "group"} {
		t.Run(scope, func(t *testing.T) {
			directory := filepath.Join(t.TempDir(), "service.log.d")
			if err := os.Mkdir(directory, 0o700); err != nil {
				t.Fatal(err)
			}
			archive := filepath.Join(directory, "api.log.1.gz")
			writeSearchFollowLog(t, archive, "ERROR historical\n")
			cfg := defaultConfig()
			cfg.Excludes, cfg.IgnoreLines = nil, nil
			pattern := directory
			if scope == "glob" || scope == "group" {
				pattern = filepath.Join(directory, "*.log*")
			}
			cfg.Groups = map[string][]string{"service": {pattern}}
			target := pattern
			if scope == "group" {
				target = "service"
			}
			resolved, queryPattern, err := interpretPositionals(cfg, []string{target, "ERROR"}, "", true, time.Time{})
			if err != nil {
				t.Fatal(err)
			}
			query, err := buildQuery(severityPattern(queryPattern), false, time.Time{}, 0, 0, false, nil)
			if err != nil {
				t.Fatal(err)
			}
			var output, diagnostics bytes.Buffer
			follower := newSearchFollower(cfg, resolved, nonHistorical(resolved.Paths), nil, &printer{stdout: &output, stderr: &diagnostics}, query)
			defer follower.closeStates()
			if !hasPersistentSearchPatterns(follower.patterns) {
				t.Fatal("missing persistent selector")
			}
			follower.rescan()
			assertSearchFollowSources(t, follower, nil)
			active := filepath.Join(directory, "new.log")
			writeSearchFollowLog(t, active, "ERROR do not backfill\n")
			follower.rescan()
			assertSearchFollowSources(t, follower, []string{active})
			writeSearchFollowLog(t, filepath.Join(directory, "new.log.1"), "ERROR new archive\n")
			file, err := os.OpenFile(active, os.O_APPEND|os.O_WRONLY, 0o600)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := file.WriteString("ERROR subsequent event\n"); err != nil {
				t.Fatal(err)
			}
			if err := file.Close(); err != nil {
				t.Fatal(err)
			}
			follower.rescan()
			follower.poll()
			if err := follower.flushFair(); err != nil {
				t.Fatal(err)
			}
			assertSearchFollowSources(t, follower, []string{active})
			if strings.Count(output.String(), "ERROR subsequent event") != 1 || strings.Contains(output.String(), "backfill") || strings.Contains(output.String(), "archive") {
				t.Fatalf("live output=%q", output.String())
			}
		})
	}
}

func runArchiveOnlyCLI(t *testing.T, binary, config string, args ...string) (int, string, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, binary, args...)
	command.Env = append(os.Environ(), "LOGC_CONFIG="+config, "NO_COLOR=1")
	var output, diagnostics bytes.Buffer
	command.Stdout, command.Stderr = &output, &diagnostics
	err := command.Run()
	if ctx.Err() != nil {
		t.Fatalf("CLI did not terminate: args=%v stderr=%s", args, &diagnostics)
	}
	code := 0
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			code = exit.ExitCode()
		} else {
			t.Fatal(err)
		}
	}
	return code, output.String(), diagnostics.String()
}
