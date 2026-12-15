package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestSubcommandHelpCLI(t *testing.T) {
	directory := t.TempDir()
	binary := filepath.Join(directory, "logc")
	buildContext, cancelBuild := context.WithTimeout(context.Background(), time.Minute)
	defer cancelBuild()
	if output, err := exec.CommandContext(buildContext, "go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, output)
	}
	malformed := filepath.Join(directory, "malformed.conf")
	if err := os.WriteFile(malformed, []byte("lines=invalid\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	fifo := filepath.Join(directory, "fifo.conf")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Fatal(err)
	}
	valid := filepath.Join(directory, "valid.conf")
	if err := os.WriteFile(valid, []byte("default_log_dir=!\ncolor=false\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	logPath := filepath.Join(directory, "help")
	if err := os.WriteFile(logPath, []byte("--help literal-match-row\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(t *testing.T, config string, args []string, wantCode int) (string, string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		command := exec.CommandContext(ctx, binary, args...)
		command.Dir = directory
		command.Env = []string{"LOGC_CONFIG=" + config, "PATH=", "HOME=" + directory, "NO_COLOR=1"}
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
			t.Fatalf("args=%q exit=%d want=%d stdout=%q stderr=%q", args, code, wantCode, &stdout, &stderr)
		}
		return stdout.String(), stderr.String()
	}
	helpText := map[string]string{
		"ls":     "logc: usage: logc ls [--category LIST] [--module LIST] [--json]\n",
		"list":   "logc: usage: logc ls [--category LIST] [--module LIST] [--json]\n",
		"where":  "logc: usage: logc where [--json] TARGET\n",
		"watch":  "logc: usage: logc watch REGEX [TARGET...] [OPTIONS]\n\nOPTIONS\n  --since DURATION    Include recent history before watching\n  -i, --ignore-case   Case-insensitive regex\n  -n, --lines N       Initial lines per file (built-in default 10)\n  --no-color         Disable colors\n  --category LIST    Filter sources by category\n  --module LIST      Filter configured source modules\n  --exclude GLOB     Exclude matching paths\n  --full             Do not truncate long rows\n  -m, --match REGEX  Explicit match regex; positionals are targets\n  -h, --help         Show this help (standalone only)\n\n--json and --all are not supported; use the terminal dashboard and --since.\n",
		"system": "logc: usage: logc system [REGEX] [--kernel] [--since DURATION | --all] [-n LINES] [-i] [-C N] [--dedup] [--json]\n",
	}
	for _, fixture := range []struct{ name, path string }{
		{"malformed", malformed}, {"directory", directory}, {"FIFO", fifo},
		{"missing", filepath.Join(directory, "missing.conf")}, {"valid", valid},
	} {
		for _, command := range []string{"ls", "list", "where", "watch", "system", "config", "docker", "completion"} {
			for _, flag := range []string{"--help", "-h"} {
				t.Run(fixture.name+"/"+command+"/"+flag, func(t *testing.T) {
					stdout, stderr := run(t, fixture.path, []string{command, flag}, 0)
					if stdout != "" || stderr == "" {
						t.Fatalf("help channels: stdout=%q stderr=%q", stdout, stderr)
					}
					if want, ok := helpText[command]; ok && stderr != want {
						t.Fatalf("stderr=%q want=%q", stderr, want)
					}
				})
			}
		}
	}
	for _, test := range []struct {
		name string
		args []string
		code int
		want string
	}{
		{"ls unknown", []string{"ls", "--bogus"}, 2, "usage: logc ls"},
		{"ls missing value", []string{"ls", "--category"}, 2, "usage: logc ls"},
		{"where missing target", []string{"where"}, 2, "usage: logc where"},
		{"where unknown", []string{"where", "--bogus"}, 2, "usage: logc where"},
		{"watch unknown", []string{"watch", "--bogus"}, 2, "unknown option --bogus"},
		{"system unknown", []string{"system", "--bogus"}, 2, "unknown option --bogus"},
		{"watch JSON", []string{"watch", "--json"}, 2, "--json is not supported"},
		{"watch all", []string{"watch", "--all"}, 2, "--all is not supported"},
	} {
		t.Run(test.name, func(t *testing.T) {
			stdout, stderr := run(t, valid, test.args, test.code)
			if stdout != "" || !strings.Contains(stderr, test.want) {
				t.Fatalf("stdout=%q stderr=%q want=%q", stdout, stderr, test.want)
			}
		})
	}
	for _, command := range []string{"ls", "list", "where", "watch", "system"} {
		for index, tail := range [][]string{
			{"-m", "--help"}, {"--", "--help"}, {"--help", "--bogus"}, {"help"},
		} {
			t.Run(fmt.Sprintf("boundary/%s/%d", command, index), func(t *testing.T) {
				code, want := 1, "invalid lines"
				if command == "ls" || command == "list" || (command == "where" && index != 3) {
					code, want = 2, "usage: logc "
				}
				stdout, stderr := run(t, malformed, append([]string{command}, tail...), code)
				if stdout != "" || !strings.Contains(stderr, want) {
					t.Fatalf("stdout=%q stderr=%q want=%q", stdout, stderr, want)
				}
			})
		}
	}
	for index, args := range [][]string{
		{"./help", "-m", "--help", "--all"},
		{"--all", "--", "help", "--help"},
	} {
		t.Run(fmt.Sprintf("literal search/%d", index), func(t *testing.T) {
			stdout, stderr := run(t, valid, args, 0)
			if !strings.Contains(stdout, "literal-match-row") || strings.Contains(stderr, "USAGE") {
				t.Fatalf("stdout=%q stderr=%q", stdout, stderr)
			}
		})
	}
	t.Run("source named help", func(t *testing.T) {
		stdout, stderr := run(t, valid, []string{"where", "help"}, 0)
		if !strings.Contains(stdout, logPath) || strings.Contains(stderr, "usage:") {
			t.Fatalf("stdout=%q stderr=%q", stdout, stderr)
		}
	})
}
