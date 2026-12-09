//go:build linux || darwin

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type installerToolchainProcess struct {
	pid, parent, group int
	state, executable  string
}

func installerToolchainProcesses(ctx context.Context) ([]installerToolchainProcess, error) {
	command := exec.CommandContext(ctx, "ps", "-axo", "pid=,ppid=,pgid=,stat=,comm=")
	command.WaitDelay = time.Second
	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("process snapshot: %w", err)
	}
	var processes []installerToolchainProcess
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		pid, pidErr := strconv.Atoi(fields[0])
		parent, parentErr := strconv.Atoi(fields[1])
		group, groupErr := strconv.Atoi(fields[2])
		if pidErr != nil || parentErr != nil || groupErr != nil {
			return nil, fmt.Errorf("invalid process snapshot line: %q", line)
		}
		processes = append(processes, installerToolchainProcess{
			pid: pid, parent: parent, group: group, state: fields[3],
			executable: filepath.Base(strings.Join(fields[4:], " ")),
		})
	}
	return processes, nil
}

func installerToolchainReady(processes []installerToolchainProcess, installer int) (int, int) {
	for _, child := range processes {
		if child.parent != installer || child.group != installer || child.executable != "go" || strings.Contains(child.state, "Z") {
			continue
		}
		for _, compiler := range processes {
			if compiler.group != installer || compiler.executable != "compile" || strings.ContainsAny(compiler.state, "ZT") {
				continue
			}
			ancestor := compiler.parent
			for depth := 0; depth < len(processes); depth++ {
				if ancestor == child.pid {
					return child.pid, compiler.pid
				}
				next := 0
				for _, process := range processes {
					if process.pid == ancestor && process.group == installer {
						next = process.parent
						break
					}
				}
				if next == 0 || next == ancestor {
					break
				}
				ancestor = next
			}
		}
	}
	return 0, 0
}

func TestInstallerRealGoCancellation(t *testing.T) {
	t.Logf("test runtime: %s %s/%s", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	goPath, err := exec.LookPath("go")
	if err != nil {
		t.Skipf("real Go toolchain unavailable: %v", err)
	}
	goPath, err = filepath.EvalSymlinks(goPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := exec.LookPath("ps"); err != nil {
		t.Skipf("POSIX ps unavailable: %v", err)
	}
	script, err := os.ReadFile("scripts/install.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, signal := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		for _, existing := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/existing=%t", signal, existing), func(t *testing.T) {
				root := t.TempDir()
				source := filepath.Join(root, "source checkout")
				caller := filepath.Join(root, "caller directory")
				temporary := filepath.Join(root, "temporary builds")
				cache := filepath.Join(root, "cold cache")
				prefix := filepath.Join(root, "installation prefix")
				installed := filepath.Join(prefix, "bin", "logc")
				for _, directory := range []string{filepath.Join(source, "scripts"), caller, temporary, cache} {
					if err := os.MkdirAll(directory, 0o755); err != nil {
						t.Fatal(err)
					}
				}
				installerWrite(t, filepath.Join(source, "scripts", "install.sh"), string(script), 0o755)
				installerWrite(t, filepath.Join(source, "go.mod"), "module installer-cancellation-test\n\ngo 1.22\n", 0o600)
				installerWrite(t, filepath.Join(source, "main.go"), "package main\nimport \"fmt\"\nvar version string\nfunc main() { fmt.Println(version) }\n", 0o600)
				sentinels := make(map[string]string)
				for _, name := range []string{"go.mod", "main.go"} {
					path := filepath.Join(source, name)
					contents, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					sentinels[path] = string(contents)
				}
				for _, directory := range []string{source, caller} {
					for _, name := range []string{"logc", "service.log"} {
						path := filepath.Join(directory, name)
						sentinels[path] = "untouched " + path + "\n"
					}
				}
				if existing {
					if err := os.MkdirAll(filepath.Dir(installed), 0o755); err != nil {
						t.Fatal(err)
					}
					sentinels[installed] = "old installed binary\n"
				}
				for path, contents := range sentinels {
					installerWrite(t, path, contents, 0o755)
				}
				outputPath := filepath.Join(root, "installer-output")
				output, err := os.Create(outputPath)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = output.Close() })
				ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
				t.Cleanup(cancel)
				command := exec.CommandContext(ctx, "/bin/sh", filepath.Join(source, "scripts", "install.sh"))
				command.Dir = caller
				command.Stdout, command.Stderr = output, output
				command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
				values := map[string]string{
					"PATH":   filepath.Dir(goPath) + string(os.PathListSeparator) + os.Getenv("PATH"),
					"PREFIX": prefix, "TMPDIR": temporary, "VERSION": "cancellation-test",
					"GOENV": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "CGO_ENABLED": "0",
					"GOPROXY": "off", "GOSUMDB": "off", "GOCACHE": cache, "GOFLAGS": "-p=1",
					"GOOS": "", "GOARCH": "", "GO111MODULE": "on", "GOMODCACHE": filepath.Join(root, "module cache"),
				}
				for _, entry := range os.Environ() {
					key, _, _ := strings.Cut(entry, "=")
					if _, replaced := values[key]; !replaced {
						command.Env = append(command.Env, entry)
					}
				}
				for key, value := range values {
					command.Env = append(command.Env, key+"="+value)
				}
				command.Cancel = func() error { return syscall.Kill(-command.Process.Pid, syscall.SIGKILL) }
				command.WaitDelay = 2 * time.Second
				if err := command.Start(); err != nil {
					t.Fatal(err)
				}
				done := make(chan error, 1)
				go func() { done <- command.Wait() }()
				joined := false
				t.Cleanup(func() {
					if err := syscall.Kill(-command.Process.Pid, syscall.SIGKILL); err != nil && !errors.Is(err, syscall.ESRCH) {
						t.Errorf("cleaning test-owned process group: %v", err)
					}
					cancel()
					if !joined {
						select {
						case <-done:
						case <-time.After(5 * time.Second):
							t.Error("installer Wait did not finish after test-owned group cleanup")
						}
					}
					cleanupContext, stopCleanup := context.WithTimeout(context.Background(), 3*time.Second)
					defer stopCleanup()
					cleanupPoll := time.NewTicker(10 * time.Millisecond)
					defer cleanupPoll.Stop()
					for {
						processes, err := installerToolchainProcesses(cleanupContext)
						if err != nil {
							t.Errorf("verifying test-owned process group cleanup: %v", err)
							return
						}
						var live []installerToolchainProcess
						for _, process := range processes {
							if process.group == command.Process.Pid && !strings.Contains(process.state, "Z") {
								live = append(live, process)
							}
						}
						if len(live) == 0 {
							return
						}
						select {
						case <-cleanupContext.Done():
							t.Errorf("live test-owned group descendants remain after SIGKILL: %+v", live)
							return
						case <-cleanupPoll.C:
						}
					}
				})
				poll := time.NewTicker(10 * time.Millisecond)
				defer poll.Stop()
				readiness, stopReadiness := context.WithTimeout(ctx, 45*time.Second)
				defer stopReadiness()
				child, compiler := 0, 0
				for child == 0 {
					processes, err := installerToolchainProcesses(readiness)
					if err != nil {
						t.Fatal(err)
					}
					candidateChild, candidateCompiler := installerToolchainReady(processes, command.Process.Pid)
					if candidateChild != 0 {
						if err := syscall.Kill(candidateCompiler, syscall.SIGSTOP); err != nil && !errors.Is(err, syscall.ESRCH) {
							t.Fatalf("pausing owned compiler: %v", err)
						}
						for {
							current, err := installerToolchainProcesses(readiness)
							if err != nil {
								t.Fatal(err)
							}
							found := false
							for _, process := range current {
								if process.pid == candidateCompiler && process.group == command.Process.Pid && process.executable == "compile" && !strings.Contains(process.state, "Z") {
									found = true
									if strings.Contains(process.state, "T") {
										child, compiler = candidateChild, candidateCompiler
									}
								}
							}
							if child != 0 || !found {
								break
							}
							select {
							case <-readiness.Done():
								t.Fatal("owned compiler never entered stopped state")
							case <-poll.C:
							}
						}
					}
					if child != 0 {
						break
					}
					select {
					case err := <-done:
						joined = true
						contents, _ := os.ReadFile(outputPath)
						t.Fatalf("installer exited before real compiler readiness: %v; %s", err, contents)
					case <-readiness.Done():
						t.Fatal("real Go child and active compile descendant never became ready")
					case <-poll.C:
					}
				}
				t.Logf("ready: installer=%d real Go child=%d confirmed paused native compiler=%d owned group=%d", command.Process.Pid, child, compiler, command.Process.Pid)
				workspaces, err := filepath.Glob(filepath.Join(temporary, "logc.*"))
				if err != nil || len(workspaces) != 1 {
					t.Fatalf("expected one installer workspace before cancellation: %v; %v", workspaces, err)
				}
				started := time.Now()
				if err := command.Process.Signal(signal); err != nil {
					t.Fatal(err)
				}
				select {
				case err := <-done:
					joined = true
					var exitError *exec.ExitError
					if !errors.As(err, &exitError) || exitError.ExitCode() != 128+int(signal) {
						contents, _ := os.ReadFile(outputPath)
						t.Fatalf("cancellation exit: %v; %s", err, contents)
					}
				case <-time.After(5 * time.Second):
					t.Fatal("installer did not exit within five seconds of cancellation")
				}
				if err := syscall.Kill(child, 0); !errors.Is(err, syscall.ESRCH) {
					t.Errorf("tracked direct Go child was not reaped: %v", err)
				}
				snapshot, stopSnapshot := context.WithTimeout(context.Background(), 2*time.Second)
				defer stopSnapshot()
				processes, err := installerToolchainProcesses(snapshot)
				if err != nil {
					t.Fatal(err)
				}
				var remaining []installerToolchainProcess
				for _, process := range processes {
					if process.group == command.Process.Pid {
						remaining = append(remaining, process)
					}
				}
				t.Logf("exit=%d within %s; remaining owned-group descendants (informational, not a contract requirement): %+v", 128+int(signal), time.Since(started), remaining)
				entries, err := filepath.Glob(filepath.Join(temporary, "logc.*"))
				if err != nil || len(entries) != 0 {
					t.Errorf("installer workspaces remain: %v; %v", entries, err)
				}
				contents, err := os.ReadFile(outputPath)
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(string(contents), "building logc cancellation-test") || strings.Contains(string(contents), "installed ") {
					t.Errorf("unexpected installer output: %s", contents)
				}
				for path, want := range sentinels {
					if got, err := os.ReadFile(path); err != nil || string(got) != want {
						t.Errorf("sentinel %s changed: %q; %v", path, got, err)
					}
				}
				if !existing {
					if _, err := os.Stat(prefix); !errors.Is(err, os.ErrNotExist) {
						t.Errorf("cancelled build created absent prefix: %v", err)
					}
				}
			})
		}
	}
}
