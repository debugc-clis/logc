package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestGroupTimeQueryFollowCLI(t *testing.T) {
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
	writeSearchFollowLog(t, filepath.Join(directory, "api.log.1.gz"), time.Now().UTC().Format(time.RFC3339)+" INFO historical-event\n")
	config := filepath.Join(root, "config")
	if err := os.WriteFile(config, []byte("default_log_dir=!\nscan_interval=40ms\nflush_interval=20ms\ngroup.service="+directory+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	outputPath := filepath.Join(root, "output")
	outputFile, err := os.Create(outputPath)
	if err != nil {
		t.Fatal(err)
	}
	defer outputFile.Close()
	followCtx, stop := context.WithTimeout(ctx, 10*time.Second)
	defer stop()
	command := exec.CommandContext(followCtx, binary, "service", "--since", "1h", "-f")
	command.Env = append(os.Environ(), "LOGC_CONFIG="+config, "NO_COLOR=1")
	command.Stdout = outputFile
	stderr, err := command.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if command.ProcessState == nil {
			_ = command.Process.Kill()
			_ = command.Wait()
		}
	}()
	scanner := bufio.NewScanner(stderr)
	ready := false
	for scanner.Scan() {
		if strings.Contains(scanner.Text(), "waiting for active log files") {
			ready = true
			break
		}
	}
	if !ready {
		t.Fatal("did not wait for active files")
	}
	active := filepath.Join(directory, "new.log")
	writeSearchFollowLog(t, active, "INFO do-not-backfill\n")
	file, err := os.OpenFile(active, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	for {
		if _, err := file.WriteString("2000-01-01T00:00:00Z INFO subsequent-old-event\n"); err != nil {
			t.Fatal(err)
		}
		time.Sleep(100 * time.Millisecond)
		output, err := os.ReadFile(outputPath)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(output), "subsequent-old-event") {
			if !strings.Contains(string(output), "historical-event") || strings.Contains(string(output), "do-not-backfill") {
				t.Fatalf("output=%q", output)
			}
			break
		}
		if followCtx.Err() != nil {
			t.Fatalf("append not followed: %q", output)
		}
	}
	if err := command.Process.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	if err := command.Wait(); err != nil {
		t.Fatal(err)
	}
}

func TestGroupTimeQueryCLI(t *testing.T) {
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
	writeSearchFollowLog(t, filepath.Join(defaults, "default.log"), now.Format(time.RFC3339)+" ERROR service needle default-leak\n")
	for _, layout := range []string{"active", "archive", "mixed"} {
		t.Run(layout, func(t *testing.T) {
			directory := filepath.Join(root, layout)
			if err := os.Mkdir(directory, 0o700); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"api.log", "api.log.1.gz"} {
				if layout == "active" && name != "api.log" || layout == "archive" && name == "api.log" {
					continue
				}
				path := filepath.Join(directory, name)
				writeSearchFollowLog(t, path, fmt.Sprintf("%s INFO selected-info\n%s ERROR selected-error\n%s INFO expired-event\n", now.Format(time.RFC3339), now.Format(time.RFC3339), now.Add(-48*time.Hour).Format(time.RFC3339)))
			}
			stale := filepath.Join(directory, "stale.log.1")
			writeSearchFollowLog(t, stale, now.Format(time.RFC3339)+" INFO stale-mtime\n")
			if err := os.Chtimes(stale, now.Add(-48*time.Hour), now.Add(-48*time.Hour)); err != nil {
				t.Fatal(err)
			}
			config := filepath.Join(directory, "config")
			content := "default_log_dir=!\ndefault_log_dir=" + defaults + "\ngroup.service=" + directory + "\ngroup.empty=" + filepath.Join(root, "absent", "*.log") + "\ngroup.ERROR=" + directory + "\ngroup.(needle)=" + directory + "\n"
			if err := os.WriteFile(config, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			for _, flags := range [][]string{nil, {"--current"}, {"--exclude", filepath.Join(directory, "*")}, {"--module", "absent"}, {"--category", "absent"}, {"--since", "2h"}} {
				args := append([]string{"--since", "1h"}, flags...)
				groupCode, groupOut, groupErr := runArchiveOnlyCLI(t, binary, config, append([]string{"service"}, args...)...)
				dirCode, dirOut, _ := runArchiveOnlyCLI(t, binary, config, append([]string{directory}, args...)...)
				if groupCode != dirCode || groupTimeEventRows(groupOut) != groupTimeEventRows(dirOut) || strings.Contains(groupErr, "matching lines") || strings.Contains(groupOut, "default-leak") || strings.Contains(groupOut, "expired-event") || strings.Contains(groupOut, "stale-mtime") {
					t.Fatalf("flags=%v group=%d %q %q directory=%d %q", flags, groupCode, groupOut, groupErr, dirCode, dirOut)
				}
				if len(flags) == 0 && (!strings.Contains(groupOut, "selected-info") || !strings.Contains(groupOut, "selected-error")) {
					t.Fatalf("missing events: %q", groupOut)
				}
			}
			for _, target := range []string{"ERROR", "(needle)", "needle"} {
				code, output, diagnostics := runArchiveOnlyCLI(t, binary, config, target, "--since", "1h")
				if code != 0 || !strings.Contains(output, "default-leak") || !strings.Contains(diagnostics, "matching lines") {
					t.Fatalf("search %q: %d %q %q", target, code, output, diagnostics)
				}
			}
			code, output, diagnostics := runArchiveOnlyCLI(t, binary, config, "empty", "--since", "1h")
			if code != 1 || output != "" || strings.Contains(diagnostics, "matching lines") {
				t.Fatalf("empty: %d %q %q", code, output, diagnostics)
			}
			code, output, diagnostics = runArchiveOnlyCLI(t, binary, config, "service", "--since", "1h", "-m", "selected-error")
			if code != 0 || !strings.Contains(output, "selected-error") || strings.Contains(output, "selected-info") || !strings.Contains(diagnostics, "matching lines") {
				t.Fatalf("explicit match: %d %q %q", code, output, diagnostics)
			}
			code, _, diagnostics = runArchiveOnlyCLI(t, binary, config, "service", "--since", "1h", "--all")
			if code != 2 || !strings.Contains(diagnostics, "--all and --since cannot be used together") {
				t.Fatalf("conflicting window: %d %q", code, diagnostics)
			}
		})
	}
}

func groupTimeEventRows(output string) string {
	var rows []string
	for _, line := range strings.Split(output, "\n") {
		if strings.HasPrefix(line, "  ") {
			rows = append(rows, line)
		}
	}
	return strings.Join(rows, "\n")
}
