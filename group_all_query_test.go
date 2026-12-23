package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestGroupAllQueryCLI(t *testing.T) {
	root := t.TempDir()
	binary := filepath.Join(root, "logc")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if output, err := exec.CommandContext(ctx, "go", "build", "-o", binary, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, output)
	}
	now := time.Now().UTC()
	defaults := filepath.Join(root, "defaults")
	if err := os.Mkdir(defaults, 0o700); err != nil {
		t.Fatal(err)
	}
	writeSearchFollowLog(t, filepath.Join(defaults, "default.log"), now.Format(time.RFC3339)+" ERROR WARN needle unknownword service default-leak\n")
	for _, layout := range []string{"active", "archive", "mixed", "missing", "excluded"} {
		t.Run(layout, func(t *testing.T) {
			directory := filepath.Join(root, layout)
			if err := os.Mkdir(directory, 0o700); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"api.log", "api.log.1", "api.log.2.gz"} {
				if layout == "missing" || layout == "active" && name != "api.log" || layout == "archive" && name == "api.log" {
					continue
				}
				writeSearchFollowLog(t, filepath.Join(directory, name), fmt.Sprintf("%s ERROR selected-error\n%s INFO selected-info\n%s ERROR expired-event\n", now.Format(time.RFC3339), now.Format(time.RFC3339), now.Add(-48*time.Hour).Format(time.RFC3339)))
			}
			config := filepath.Join(directory, "config")
			content := "default_log_dir=!\ndefault_log_dir=" + defaults + "\ngroup.service=" + directory + "\ngroup.ERROR=" + directory + "\ngroup.WARN=" + directory + "\ngroup.(needle)=" + directory + "\n"
			if layout == "excluded" {
				content += "exclude=" + filepath.Join(directory, "*") + "\n"
			}
			if err := os.WriteFile(config, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			for _, flags := range [][]string{
				nil, {"-f"}, {"--current"}, {"--json"}, {"--json", "--current", "-f"},
				{"--category", "absent"}, {"--module", "absent"}, {"--exclude", filepath.Join(directory, "*")}, {"-m", ""},
			} {
				t.Run(fmt.Sprint(flags), func(t *testing.T) {
					args := append([]string{"service", "--all"}, flags...)
					code, output, diagnostics := runArchiveOnlyCLI(t, binary, config, args...)
					if code != 2 || output != "" || diagnostics != "logc: error: --all requires a search expression\n" {
						t.Fatalf("args=%q code=%d stdout=%q stderr=%q", args, code, output, diagnostics)
					}
				})
			}
			for _, validation := range []struct {
				args []string
				want string
			}{
				{[]string{"--since", "1h"}, "--all and --since cannot be used together"},
				{[]string{"--since", "invalid"}, `invalid --since "invalid"`},
				{[]string{"--since", ""}, `invalid --since ""`},
				{[]string{"--unknown"}, "unknown option --unknown"},
				{[]string{"-C", "-1"}, `invalid context "-1"`},
			} {
				code, output, diagnostics := runArchiveOnlyCLI(t, binary, config, append([]string{"service", "--all"}, validation.args...)...)
				if code != 2 || output != "" || !strings.Contains(diagnostics, validation.want) || strings.Contains(diagnostics, "--all requires a search expression") {
					t.Fatalf("validation=%q code=%d stdout=%q stderr=%q", validation.args, code, output, diagnostics)
				}
			}
			for _, target := range []string{"ERROR", "WARN", "(needle)", "unknownword"} {
				code, output, diagnostics := runArchiveOnlyCLI(t, binary, config, target, "--all")
				if code != 0 || !strings.Contains(output, "default-leak") || strings.Contains(output, "selected-") || !strings.Contains(diagnostics, "matching lines") {
					t.Fatalf("query=%q code=%d stdout=%q stderr=%q", target, code, output, diagnostics)
				}
			}
			if layout == "missing" || layout == "excluded" {
				return
			}
			for _, pattern := range []string{"ERROR", ".*"} {
				for _, jsonOutput := range []bool{false, true} {
					args := []string{"service", "--all", "-m", pattern}
					if jsonOutput {
						args = append(args, "--json")
					}
					code, output, diagnostics := runArchiveOnlyCLI(t, binary, config, args...)
					if code != 0 || !strings.Contains(output, "selected-error") || !strings.Contains(output, "expired-event") || strings.Contains(output, "default-leak") || strings.Contains(output, "selected-info") != (pattern == ".*") {
						t.Fatalf("explicit=%q code=%d stdout=%q stderr=%q", args, code, output, diagnostics)
					}
					if jsonOutput {
						for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
							if !json.Valid([]byte(line)) {
								t.Fatalf("invalid JSON row: %q", line)
							}
						}
					}
				}
			}
			for _, flags := range [][]string{nil, {"--current"}, {"--json"}} {
				args := append([]string{"service", "--since", "1h"}, flags...)
				code, output, diagnostics := runArchiveOnlyCLI(t, binary, config, args...)
				if layout == "archive" && len(flags) > 0 && flags[0] == "--current" {
					if code != 1 || output != "" || !strings.Contains(diagnostics, "no log files matched") {
						t.Fatalf("time-only=%q code=%d stdout=%q stderr=%q", args, code, output, diagnostics)
					}
					continue
				}
				if code != 0 || !strings.Contains(output, "selected-info") || !strings.Contains(output, "selected-error") || strings.Contains(output, "expired-event") || strings.Contains(output, "default-leak") || strings.Contains(diagnostics, "matching lines") {
					t.Fatalf("time-only=%q code=%d stdout=%q stderr=%q", args, code, output, diagnostics)
				}
			}
			for _, targets := range [][]string{
				{directory}, {filepath.Join(directory, "*.log*")},
				{"service", directory}, {directory, filepath.Join(directory, "*.log*")},
			} {
				code, output, diagnostics := runArchiveOnlyCLI(t, binary, config, append(targets, "--all")...)
				wantCode, wantError := 2, "--all requires a search expression"
				if layout == "archive" && targets[0] != "service" {
					wantCode, wantError = 1, "no log files matched"
				}
				if layout == "archive" && targets[0] == "service" {
					wantCode, wantError = 0, "0 matching lines"
				}
				if code != wantCode || output != "" || !strings.Contains(diagnostics, wantError) {
					t.Fatalf("targets=%q code=%d stdout=%q stderr=%q", targets, code, output, diagnostics)
				}
			}
		})
	}
}
