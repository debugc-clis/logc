package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestSystemOutputFailures(t *testing.T) {
	for _, jsonMode := range []bool{false, true} {
		for _, short := range []bool{false, true} {
			for _, mode := range []string{"finite", "silent", "flood", "exit"} {
				phases := 6
				if jsonMode {
					phases = 4
				}
				for phase := 1; phase <= phases; phase++ {
					if phase == phases && (mode == "silent" || mode == "flood") {
						continue
					}
					for _, cancelOnFailure := range []bool{false, true} {
						t.Run(fmt.Sprintf("json=%v/short=%v/%s/phase=%d/cancel=%v", jsonMode, short, mode, phase, cancelOnFailure), func(t *testing.T) {
							t.Parallel()
							ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
							defer cancel()
							command := exec.Command(os.Args[0], "-test.run=^TestDockerOutputProducer$")
							command.Env = append(os.Environ(), "LOGC_DOCKER_OUTPUT_PRODUCER="+mode)
							cause := errors.New("native sink failed")
							writer := &dockerFailWriter{failAt: phase, short: short, cause: cause}
							if cancelOnFailure {
								writer.onFailure = cancel
							}
							err := runFilteredCommand(ctx, command, "systemd:api", Query{Dedup: true}, &printer{stdout: writer, json: jsonMode, stderr: io.Discard})
							if short {
								cause = io.ErrShortWrite
							}
							var outputErr *systemOutputError
							if !errors.As(err, &outputErr) || outputErr.Source != "systemd:api" || !errors.Is(err, cause) || !strings.Contains(fmt.Sprint(err), "systemd:api") {
								t.Fatalf("error=%v, want source-aware %v", err, cause)
							}
							if !systemCommandFailed(ctx, err) || writer.calls != phase || (!cancelOnFailure && ctx.Err() != nil) {
								t.Fatalf("error=%v writes=%d context=%v", err, writer.calls, ctx.Err())
							}
							if command.ProcessState == nil {
								t.Fatal("owned reader not reaped")
							}
							if err := command.Process.Signal(syscall.Signal(0)); !errors.Is(err, os.ErrProcessDone) {
								t.Fatalf("owned reader still live: %v", err)
							}
						})
					}
				}
			}
		}
	}
}

func TestSystemOutputProducer(t *testing.T) {
	mode := os.Getenv("LOGC_SYSTEM_OUTPUT_PRODUCER")
	if mode == "" {
		return
	}
	if mode == "descendant" {
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(0)
	}
	if strings.HasPrefix(mode, "inherited") {
		child := exec.Command(os.Args[0], "-test.run=^TestSystemOutputProducer$")
		child.Env = append(os.Environ(), "LOGC_SYSTEM_OUTPUT_PRODUCER=descendant")
		child.Stdin = os.NewFile(3, "gate")
		child.Stderr = os.Stderr
		if mode == "inherited-both" {
			child.Stdout = os.Stdout
		}
		if err := child.Start(); err != nil {
			os.Exit(2)
		}
		fmt.Fprintln(os.Stdout, "ERROR inherited")
		fmt.Fprintln(os.Stderr, "unfiltered diagnostic")
		if mode == "inherited-stderr" {
			os.Exit(0)
		}
		_ = child.Wait()
		os.Exit(0)
	}
	if mode == "silent" {
		time.Sleep(30 * time.Second)
		os.Exit(0)
	}
	if mode == "oversized" {
		fmt.Fprintln(os.Stdout, strings.Repeat("x", 3*1024*1024))
		time.Sleep(30 * time.Second)
		os.Exit(0)
	}
	fmt.Fprintln(os.Stderr, "unfiltered diagnostic")
	for index := 0; index < 10000; index++ {
		fmt.Fprintf(os.Stdout, "ERROR %d\r\n", index)
	}
	os.Exit(0)
}

func TestSystemOutputInheritedTransports(t *testing.T) {
	for _, mode := range []string{"inherited-both", "inherited-stderr"} {
		for _, phase := range []string{"error", "short", "cancel", "cancel-after-exit"} {
			t.Run(mode+"/"+phase, func(t *testing.T) {
				gateReader, gateWriter, err := os.Pipe()
				if err != nil {
					t.Fatal(err)
				}
				defer gateReader.Close()
				defer gateWriter.Close()
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				command := exec.Command(os.Args[0], "-test.run=^TestSystemOutputProducer$")
				command.Env = append(os.Environ(), "LOGC_SYSTEM_OUTPUT_PRODUCER="+mode)
				command.ExtraFiles = []*os.File{gateReader}
				cause := errors.New("native inherited output failed")
				writer := io.Writer(&dockerFailWriter{failAt: 1, cause: cause, short: phase == "short"})
				if phase == "cancel" {
					writer = dockerCancelWriter{cancel: cancel}
				}
				if phase == "cancel-after-exit" {
					writer = io.Discard
					timer := time.AfterFunc(150*time.Millisecond, cancel)
					defer timer.Stop()
				}
				result := make(chan error, 1)
				go func() {
					result <- runFilteredCommand(ctx, command, "system", Query{}, &printer{stdout: writer, stderr: io.Discard})
				}()
				select {
				case err = <-result:
				case <-time.After(2 * time.Second):
					gateWriter.Close()
					cancel()
					select {
					case <-result:
					case <-time.After(3 * time.Second):
						t.Fatal("cleanup failed to join")
					}
					t.Fatal("waited on descendant-held transport")
				}
				if strings.HasPrefix(phase, "cancel") {
					if !errors.Is(err, context.Canceled) || systemCommandFailed(ctx, err) {
						t.Fatalf("healthy cancellation: %v", err)
					}
				} else {
					if phase == "short" {
						cause = io.ErrShortWrite
					}
					if !isSystemOutputError(err) || !errors.Is(err, cause) || ctx.Err() != nil {
						t.Fatalf("output failure: %v context=%v", err, ctx.Err())
					}
				}
				if command.ProcessState == nil {
					t.Fatal("owned reader not reaped")
				}
			})
		}
	}
}

func TestSystemOutputHealthyEOF(t *testing.T) {
	for _, jsonMode := range []bool{false, true} {
		t.Run(fmt.Sprint(jsonMode), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			command := exec.Command(os.Args[0], "-test.run=^TestSystemOutputProducer$")
			command.Env = append(os.Environ(), "LOGC_SYSTEM_OUTPUT_PRODUCER=buffered")
			var output, diagnostic bytes.Buffer
			err := runFilteredCommand(ctx, command, "system", Query{}, &printer{stdout: &output, stderr: &diagnostic, json: jsonMode, sourceMeta: func(string) (string, string) { return "system", "host" }})
			if err != nil || diagnostic.String() != "unfiltered diagnostic\n" || strings.Contains(output.String(), "diagnostic") || strings.Contains(output.String(), "\r") {
				t.Fatalf("error=%v diagnostic=%q", err, diagnostic.String())
			}
			if jsonMode {
				decoder := json.NewDecoder(&output)
				for index := 0; index < 10000; index++ {
					var event struct {
						Path, Category, Module string
						Lines                  []string
					}
					if err := decoder.Decode(&event); err != nil || event.Path != "system" || event.Category != "system" || event.Module != "host" || len(event.Lines) != 1 || event.Lines[0] != fmt.Sprintf("ERROR %d", index) {
						t.Fatalf("event %d: %+v, error=%v", index, event, err)
					}
				}
			} else if strings.Count(output.String(), "  ERROR ") != 10000 || !strings.HasSuffix(output.String(), "  ERROR 9999\n") {
				t.Fatal("healthy EOF lost buffered lines")
			}
		})
	}
}

func TestSystemOutputCancellationAndOversized(t *testing.T) {
	for _, mode := range []string{"silent", "oversized"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			command := exec.Command(os.Args[0], "-test.run=^TestSystemOutputProducer$")
			command.Env = append(os.Environ(), "LOGC_SYSTEM_OUTPUT_PRODUCER="+mode)
			result := make(chan error, 1)
			go func() {
				result <- runFilteredCommand(ctx, command, "system", Query{}, &printer{stdout: io.Discard, stderr: io.Discard})
			}()
			if mode == "silent" {
				time.AfterFunc(100*time.Millisecond, cancel)
			}
			select {
			case err := <-result:
				if err == nil || isSystemOutputError(err) || (mode == "silent" && !errors.Is(err, context.Canceled)) || (mode == "oversized" && !strings.Contains(err.Error(), "token too long")) {
					t.Fatalf("unexpected error: %v", err)
				}
			case <-time.After(3 * time.Second):
				cancel()
				<-result
				t.Fatal("failed to stop immediate reader")
			}
			if command.ProcessState == nil {
				t.Fatal("reader not reaped")
			}
		})
	}
}

func TestSystemOutputStartFailure(t *testing.T) {
	for attempt := 0; attempt < 30; attempt++ {
		command := exec.Command(filepath.Join(t.TempDir(), "missing"))
		if err := runFilteredCommand(context.Background(), command, "system", Query{}, &printer{stdout: io.Discard, stderr: io.Discard}); err == nil || isSystemOutputError(err) {
			t.Fatalf("start error: %v", err)
		}
		for _, transport := range []io.Writer{command.Stdout, command.Stderr} {
			if _, err := transport.Write([]byte("closed")); !errors.Is(err, os.ErrClosed) {
				t.Fatalf("start failure leaked transport: %v", err)
			}
		}
	}
}

func TestSystemOutputHealthyFiltering(t *testing.T) {
	for _, jsonMode := range []bool{false, true} {
		t.Run(fmt.Sprint(jsonMode), func(t *testing.T) {
			query, err := buildQuery("ERROR", false, time.Time{}, 1, 1, true, []string{"ignore"})
			if err != nil {
				t.Fatal(err)
			}
			command := exec.Command("/bin/sh", "-c", "printf 'skip\\nbefore\\r\\nERROR one\\nignore\\nafter\\nERROR last\\nERROR last\\n'")
			var output bytes.Buffer
			if err := runFilteredCommand(context.Background(), command, "system\x1b[31m", query, &printer{stdout: &output, stderr: io.Discard, json: jsonMode}); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(output.String(), "skip") || strings.Contains(output.String(), "ignore") || strings.Contains(output.String(), "\r") || strings.Contains(output.String(), "\x1b") {
				t.Fatalf("filter/sanitization changed: %q", output.String())
			}
			for _, selected := range []string{"before", "ERROR one", "after", "ERROR last", "previous line repeated 1 additional times"} {
				if strings.Count(output.String(), selected) != 1 {
					t.Fatalf("missing/repeated %q: %s", selected, output.String())
				}
			}
		})
	}
}

func TestSystemOutputNonzeroHelper(t *testing.T) {
	command := exec.Command("/bin/sh", "-c", "printf 'ERROR event\\n'; printf 'diagnostic\\n' >&2; exit 7")
	var output, diagnostic bytes.Buffer
	err := runFilteredCommand(context.Background(), command, "system", Query{}, &printer{stdout: &output, stderr: &diagnostic})
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 7 || !strings.Contains(output.String(), "ERROR event") || diagnostic.String() != "diagnostic\n" {
		t.Fatalf("exit=%v stdout=%q stderr=%q", err, output.String(), diagnostic.String())
	}
}

func TestSystemOutputStderrFailureCause(t *testing.T) {
	for _, short := range []bool{false, true} {
		t.Run(fmt.Sprint(short), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			cause := errors.New("stderr destination failed")
			writer := &dockerFailWriter{failAt: 1, short: short, cause: cause}
			command := exec.Command("/bin/sh", "-c", "printf 'diagnostic\\n' >&2; exec /bin/sleep 30")
			err := runFilteredCommand(ctx, command, "system", Query{}, &printer{stdout: io.Discard, stderr: writer})
			if short {
				cause = io.ErrShortWrite
			}
			if !errors.Is(err, cause) || isSystemOutputError(err) || ctx.Err() != nil || writer.calls != 1 {
				t.Fatalf("stderr error=%v calls=%d context=%v", err, writer.calls, ctx.Err())
			}
			if command.ProcessState == nil {
				t.Fatal("stderr failure did not reap reader")
			}
		})
	}
}

func TestSystemOutputCLIHelper(t *testing.T) {
	if os.Getenv("LOGC_SYSTEM_OUTPUT_CLI") != "1" {
		return
	}
	for index, arg := range os.Args {
		if arg == "--" {
			os.Args = append([]string{"logc"}, os.Args[index+1:]...)
			os.Exit(realMain())
		}
	}
	os.Exit(2)
}

func TestSystemOutputCLIExit(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux journalctl CLI routing")
	}
	for _, jsonMode := range []bool{false, true} {
		for _, mode := range []string{"finite", "silent", "flood", "sigpipe", "system-finite", "system-silent", "system-flood", "system-sigpipe"} {
			t.Run(fmt.Sprintf("json=%v/%s", jsonMode, mode), func(t *testing.T) {
				directory := t.TempDir()
				helperMode := strings.TrimPrefix(mode, "system-")
				script := "#!/bin/sh\nprintf 'ERROR event\\n'\n"
				if helperMode == "silent" {
					script += "exec /bin/sleep 30\n"
				} else if helperMode == "flood" {
					script += "while :; do printf 'ERROR flood\\n'; done\n"
				}
				if err := os.WriteFile(filepath.Join(directory, "journalctl"), []byte(script), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(directory, "dmesg"), []byte(script), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(directory, "systemctl"), []byte("#!/bin/sh\nprintf 'loaded\\n'\n"), 0700); err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(directory, "readonly")
				if err := os.WriteFile(path, nil, 0600); err != nil {
					t.Fatal(err)
				}
				readonly, err := os.Open(path)
				if err != nil {
					t.Fatal(err)
				}
				defer readonly.Close()
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				args := []string{"-test.run=^TestSystemOutputCLIHelper$", "--", "@logc-output-fixture.service", "-m", "ERROR", "--all"}
				source := "systemd:logc-output-fixture.service"
				if strings.HasPrefix(mode, "system-") {
					args = []string{"-test.run=^TestSystemOutputCLIHelper$", "--", "system", "--kernel", "ERROR"}
					source = "system"
				}
				if jsonMode {
					args = append(args, "--json")
				}
				command := exec.CommandContext(ctx, os.Args[0], args...)
				command.Env = append(os.Environ(), "LOGC_SYSTEM_OUTPUT_CLI=1", "PATH="+directory, "LOGC_CONFIG="+filepath.Join(directory, "missing.conf"))
				command.Stdout = readonly
				if helperMode == "sigpipe" {
					reader, writer, err := os.Pipe()
					if err != nil {
						t.Fatal(err)
					}
					reader.Close()
					defer writer.Close()
					command.Stdout = writer
				}
				var diagnostic bytes.Buffer
				command.Stderr = &diagnostic
				err = command.Run()
				var exitErr *exec.ExitError
				if !errors.As(err, &exitErr) || ctx.Err() != nil {
					t.Fatalf("exit=%v context=%v stderr=%s", err, ctx.Err(), &diagnostic)
				}
				if helperMode == "sigpipe" {
					status, ok := exitErr.Sys().(syscall.WaitStatus)
					if !ok || !status.Signaled() || status.Signal() != syscall.SIGPIPE {
						t.Fatalf("SIGPIPE changed: %v", err)
					}
				} else if exitErr.ExitCode() != 1 || !strings.Contains(diagnostic.String(), "failed to write logs from "+source) {
					t.Fatalf("exit=%v stderr=%s", err, &diagnostic)
				}
			})
		}
	}
}
