package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestConfigArgsCLI(t *testing.T) {
	root := t.TempDir()
	binary := filepath.Join(root, "logc")
	buildContext, cancelBuild := context.WithTimeout(context.Background(), time.Minute)
	defer cancelBuild()
	if output, err := exec.CommandContext(buildContext, "go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	run := func(t *testing.T, path string, args []string, wantCode int) (string, string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		command := exec.CommandContext(ctx, binary, args...)
		command.Dir = root
		command.Env = []string{"LOGC_CONFIG=" + path, "HOME=" + root, "PATH=", "NO_COLOR=1"}
		var stdout, stderr bytes.Buffer
		command.Stdout, command.Stderr = &stdout, &stderr
		err := command.Run()
		if ctx.Err() != nil {
			t.Fatalf("command blocked: args=%q stdout=%q stderr=%q", args, &stdout, &stderr)
		}
		code := 0
		if err != nil {
			exit, ok := err.(*exec.ExitError)
			if !ok {
				t.Fatal(err)
			}
			code = exit.ExitCode()
		}
		if code != wantCode {
			t.Errorf("args=%q exit=%d want=%d stdout=%q stderr=%q", args, code, wantCode, &stdout, &stderr)
		}
		return stdout.String(), stderr.String()
	}
	const usage = "logc: usage: logc config {init [--force]|path|show}\n"
	for _, kind := range []string{"valid", "missing", "malformed", "directory", "FIFO"} {
		t.Run(kind, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config")
			body := "lines=37\n"
			switch kind {
			case "valid", "malformed":
				if kind == "malformed" {
					body = "lines=invalid\n"
				}
				if err := os.WriteFile(path, []byte(body), 0o640); err != nil {
					t.Fatal(err)
				}
			case "directory":
				if err := os.Mkdir(path, 0o750); err != nil {
					t.Fatal(err)
				}
			case "FIFO":
				if err := syscall.Mkfifo(path, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			before, beforeErr := os.Lstat(path)
			assertUnchanged := func(t *testing.T) {
				t.Helper()
				after, err := os.Lstat(path)
				if os.IsNotExist(beforeErr) {
					if !os.IsNotExist(err) {
						t.Fatalf("missing config created: %v", err)
					}
					return
				}
				if err != nil || after.Mode() != before.Mode() || !os.SameFile(before, after) {
					t.Fatalf("config identity/mode changed: %v", err)
				}
				if before.Mode().IsRegular() {
					got, err := os.ReadFile(path)
					if err != nil || string(got) != body {
						t.Fatalf("config bytes changed: %q %v", got, err)
					}
				}
			}
			for _, head := range [][]string{{"config", "path"}, {"config", "show"}, {"config", "help"}, {"config", "-h"}, {"config", "--help"}, {"show-config"}, {"config", "init"}, {"init-config"}} {
				tails := [][]string{{"extra"}, {"--help"}, {"--force", "extra"}, {"--force", "--force"}, {"--bogus"}, {"--"}, {""}, {"-h"}}
				if head[len(head)-1] != "init" && head[0] != "init-config" {
					tails = append(tails, []string{"--force"})
				}
				for _, tail := range tails {
					args := append(append([]string{}, head...), tail...)
					t.Run(strings.Join(args, " "), func(t *testing.T) {
						stdout, stderr := run(t, path, args, 2)
						want := usage
						if head[len(head)-1] == "init" || head[0] == "init-config" {
							want = "logc: usage: logc config init [--force]\n"
						}
						if stdout != "" || stderr != want {
							t.Errorf("stdout=%q stderr=%q want=%q", stdout, stderr, want)
						}
						assertUnchanged(t)
					})
				}
			}
			for _, args := range [][]string{{"config"}, {"config", "path"}, {"config", "help"}, {"config", "-h"}, {"config", "--help"}} {
				stdout, stderr := run(t, path, args, 0)
				if len(args) == 1 || args[1] == "path" {
					if stdout != path+"\n" || stderr != "" {
						t.Errorf("path: stdout=%q stderr=%q", stdout, stderr)
					}
				} else if stdout != "" || stderr != usage {
					t.Errorf("help: stdout=%q stderr=%q", stdout, stderr)
				}
			}
			if kind != "FIFO" {
				for _, args := range [][]string{{"config", "show"}, {"show-config"}} {
					code := 0
					if kind == "malformed" || kind == "directory" {
						code = 1
					}
					stdout, stderr := run(t, path, args, code)
					if code == 1 {
						if stdout != "" || !strings.HasPrefix(stderr, "logc: ") || strings.Contains(stderr, "usage:") {
							t.Errorf("load error channels: stdout=%q stderr=%q", stdout, stderr)
						}
					} else {
						lines := "lines=10\n"
						if kind == "valid" {
							lines = "lines=37\n"
						}
						if stderr != "" || !strings.Contains(stdout, "config="+path+"\n") || !strings.Contains(stdout, lines) || !strings.Contains(stdout, "scan_interval=") {
							t.Errorf("merged output: stdout=%q stderr=%q", stdout, stderr)
						}
					}
				}
			}
			assertUnchanged(t)
		})
	}
	for _, head := range [][]string{{"config", "init"}, {"init-config"}} {
		t.Run(strings.Join(head, " ")+" lifecycle", func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config")
			stdout, stderr := run(t, path, head, 0)
			if stdout != "created "+path+"\n" || stderr != "" {
				t.Fatalf("init channels: stdout=%q stderr=%q", stdout, stderr)
			}
			original, err := os.ReadFile(path)
			if err != nil || len(original) == 0 {
				t.Fatalf("generated config: %q %v", original, err)
			}
			body := []byte("lines=invalid\n")
			if err := os.WriteFile(path, body, 0o600); err != nil {
				t.Fatal(err)
			}
			before, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			stdout, stderr = run(t, path, head, 1)
			got, readErr := os.ReadFile(path)
			after, statErr := os.Stat(path)
			if stdout != "" || !strings.Contains(stderr, "already exists:") || readErr != nil || !bytes.Equal(got, body) || statErr != nil || after.Mode() != before.Mode() {
				t.Fatalf("overwrite protection: stdout=%q stderr=%q bytes=%q read=%v stat=%v", stdout, stderr, got, readErr, statErr)
			}
			stdout, stderr = run(t, path, append(append([]string{}, head...), "--force"), 0)
			got, err = os.ReadFile(path)
			if stdout != "created "+path+"\n" || stderr != "" || err != nil || !bytes.Equal(got, original) {
				t.Fatalf("force parity: stdout=%q stderr=%q read=%v", stdout, stderr, err)
			}
		})
	}
}
