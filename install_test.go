package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

type installerFixture struct {
	root, checkout, caller, temporary, script, tools string
}

func newInstallerFixture(t *testing.T) installerFixture {
	t.Helper()
	root := t.TempDir()
	fixture := installerFixture{
		root: root, checkout: filepath.Join(root, "source checkout"),
		caller: filepath.Join(root, "caller directory"), temporary: filepath.Join(root, "temporary builds"),
		tools: filepath.Join(root, "fake tools"),
	}
	fixture.script = filepath.Join(fixture.checkout, "scripts", "install.sh")
	for _, directory := range []string{filepath.Dir(fixture.script), fixture.caller, fixture.temporary, fixture.tools} {
		if err := os.MkdirAll(directory, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	script, err := os.ReadFile("scripts/install.sh")
	if err != nil {
		t.Fatal(err)
	}
	installerWrite(t, fixture.script, string(script), 0o755)
	installerWrite(t, filepath.Join(fixture.tools, "go"), `#!/bin/sh
set -eu
[ "$PWD" = "$EXPECTED_SOURCE" ]
[ "$#" = 7 ]
[ "$1" = build ] && [ "$2" = -trimpath ] && [ "$3" = -ldflags ]
[ "$4" = "-s -w -X main.version=$EXPECTED_VERSION" ]
[ "$5" = -o ] && [ "$7" = . ]
case "$6" in "$TMPDIR"/logc.*/logc) ;; *) exit 91 ;; esac
[ -d "${6%/logc}" ]
printf '%s\n' "$6" > "$FIXTURE_ROOT/build-output"
printf 'built binary\n' > "$6"
case "$BUILD_MODE" in
fail) exit 42 ;;
block)
  trap 'printf stopped > "$FIXTURE_ROOT/stopped"; exit 143' TERM
  exec 3<> "$FIXTURE_ROOT/gate"
  printf '%s\n' "$$" > "$FIXTURE_ROOT/child-pid"
  printf ready > "$FIXTURE_ROOT/ready"
  read -r value <&3
  ;;
esac
`, 0o755)
	for _, directory := range []string{fixture.checkout, fixture.caller} {
		installerWrite(t, filepath.Join(directory, "logc"), "caller sentinel\n", 0o600)
		installerWrite(t, filepath.Join(directory, "service.log"), "log sentinel\n", 0o600)
	}
	return fixture
}

func installerWrite(t *testing.T, path, contents string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(contents), mode); err != nil {
		t.Fatal(err)
	}
}

func (fixture installerFixture) command(t *testing.T, caller, prefix, version, mode string) *exec.Cmd {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	command := exec.CommandContext(ctx, "/bin/sh", fixture.script)
	command.Dir = caller
	values := map[string]string{
		"PATH":   fixture.tools + string(os.PathListSeparator) + os.Getenv("PATH"),
		"PREFIX": prefix, "VERSION": version, "TMPDIR": fixture.temporary,
		"EXPECTED_SOURCE": fixture.checkout, "EXPECTED_VERSION": version,
		"FIXTURE_ROOT": fixture.root, "BUILD_MODE": mode, "CDPATH": fixture.root,
	}
	if version == "" {
		values["EXPECTED_VERSION"] = "dev"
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
	command.Cancel = func() error { return command.Process.Signal(syscall.SIGTERM) }
	command.WaitDelay = 2 * time.Second
	return command
}

func (fixture installerFixture) checkUntouched(t *testing.T) {
	t.Helper()
	entries, err := os.ReadDir(fixture.temporary)
	if err != nil || len(entries) != 0 {
		t.Errorf("temporary builds remain: %v, %v", entries, err)
	}
	for _, directory := range []string{fixture.checkout, fixture.caller} {
		for name, want := range map[string]string{"logc": "caller sentinel\n", "service.log": "log sentinel\n"} {
			got, err := os.ReadFile(filepath.Join(directory, name))
			if err != nil || string(got) != want {
				t.Errorf("%s/%s changed: %q, %v", directory, name, got, err)
			}
		}
	}
}

func TestInstallerSuccess(t *testing.T) {
	for _, inside := range []bool{true, false} {
		t.Run(strconv.FormatBool(inside), func(t *testing.T) {
			fixture := newInstallerFixture(t)
			caller, version := fixture.caller, "v1.2.3-test"
			if inside {
				caller, version = fixture.checkout, ""
			}
			prefix := "relative prefix"
			command := fixture.command(t, caller, prefix, version, "success")
			if output, err := command.CombinedOutput(); err != nil {
				t.Fatalf("installer: %v\n%s", err, output)
			}
			installed := filepath.Join(caller, prefix, "bin", "logc")
			contents, err := os.ReadFile(installed)
			if err != nil || string(contents) != "built binary\n" {
				t.Fatalf("installed binary: %q, %v", contents, err)
			}
			info, err := os.Stat(installed)
			if err != nil || info.Mode().Perm() != 0o755 {
				t.Fatalf("installed mode: %v, %v", info, err)
			}
			fixture.checkUntouched(t)
		})
	}
}

func TestInstallerDefaultPrefix(t *testing.T) {
	fixture := newInstallerFixture(t)
	installerWrite(t, filepath.Join(fixture.tools, "install"), "#!/bin/sh\nprintf '%s\\n' \"$@\" >> \"$FIXTURE_ROOT/install-args\"\n", 0o755)
	command := fixture.command(t, fixture.caller, "", "", "success")
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("default prefix: %v\n%s", err, output)
	}
	buildOutput, err := os.ReadFile(filepath.Join(fixture.root, "build-output"))
	if err != nil {
		t.Fatal(err)
	}
	arguments, err := os.ReadFile(filepath.Join(fixture.root, "install-args"))
	want := "-d\n/usr/local/bin\n-m\n755\n" + strings.TrimSpace(string(buildOutput)) + "\n/usr/local/bin/logc\n"
	if err != nil || string(arguments) != want {
		t.Fatalf("default install arguments: %q, %v", arguments, err)
	}
	fixture.checkUntouched(t)
}

func TestInstallerRelativeEnvironmentPaths(t *testing.T) {
	for _, temporary := range []string{"relative temporary builds", "-temporary builds"} {
		t.Run(temporary, func(t *testing.T) {
			fixture := newInstallerFixture(t)
			fixture.temporary = filepath.Join(fixture.caller, temporary)
			if err := os.Mkdir(fixture.temporary, 0o755); err != nil {
				t.Fatal(err)
			}
			command := fixture.command(t, fixture.caller, "-local prefix", "dev", "success")
			for index, entry := range command.Env {
				if strings.HasPrefix(entry, "TMPDIR=") {
					command.Env[index] = "TMPDIR=" + temporary
				}
			}
			if output, err := command.CombinedOutput(); err != nil {
				t.Fatalf("relative environment: %v\n%s", err, output)
			}
			installed := filepath.Join(fixture.caller, "-local prefix", "bin", "logc")
			if contents, err := os.ReadFile(installed); err != nil || string(contents) != "built binary\n" {
				t.Fatalf("relative installation: %q, %v", contents, err)
			}
			fixture.checkUntouched(t)
		})
	}
}

func TestInstallerBuildFailure(t *testing.T) {
	for _, existing := range []bool{true, false} {
		t.Run(strconv.FormatBool(existing), func(t *testing.T) {
			fixture := newInstallerFixture(t)
			prefix := filepath.Join(fixture.root, "installation prefix")
			installed := filepath.Join(prefix, "bin", "logc")
			if existing {
				if err := os.MkdirAll(filepath.Dir(installed), 0o755); err != nil {
					t.Fatal(err)
				}
				installerWrite(t, installed, "old binary", 0o755)
			}
			output, err := fixture.command(t, fixture.caller, prefix, "dev", "fail").CombinedOutput()
			if err == nil {
				t.Fatalf("build failure succeeded: %s", output)
			}
			if _, err := os.Stat(filepath.Join(fixture.root, "build-output")); err != nil {
				t.Fatalf("fake build not reached: %v; output=%s", err, output)
			}
			if existing {
				contents, err := os.ReadFile(installed)
				if err != nil || string(contents) != "old binary" {
					t.Fatalf("existing install changed: %q, %v", contents, err)
				}
			} else if _, err := os.Stat(prefix); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("prefix created before successful build: %v", err)
			}
			fixture.checkUntouched(t)
		})
	}
}

func TestInstallerInstallFailure(t *testing.T) {
	for _, failAt := range []string{"-d", "-m"} {
		t.Run(failAt, func(t *testing.T) {
			fixture := newInstallerFixture(t)
			installerWrite(t, filepath.Join(fixture.tools, "install"), "#!/bin/sh\nset -eu\n[ -f \"$FIXTURE_ROOT/build-output\" ]\n[ \"$1\" != "+failAt+" ] || exit 43\n", 0o755)
			output, err := fixture.command(t, fixture.caller, "relative prefix", "dev", "success").CombinedOutput()
			var exitError *exec.ExitError
			if !errors.As(err, &exitError) || exitError.ExitCode() != 43 {
				t.Fatalf("install failure: %v; %s", err, output)
			}
			fixture.checkUntouched(t)
		})
	}
}

func TestInstallerCancellation(t *testing.T) {
	for _, signal := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		t.Run(signal.String(), func(t *testing.T) {
			fixture := newInstallerFixture(t)
			if err := syscall.Mkfifo(filepath.Join(fixture.root, "gate"), 0o600); err != nil {
				t.Fatal(err)
			}
			prefix := filepath.Join(fixture.root, "not installed")
			command := fixture.command(t, fixture.caller, prefix, "dev", "block")
			var output bytes.Buffer
			command.Stdout, command.Stderr = &output, &output
			if err := command.Start(); err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() { done <- command.Wait() }()
			joined, childReaped := false, false
			t.Cleanup(func() {
				if !childReaped {
					if data, err := os.ReadFile(filepath.Join(fixture.root, "child-pid")); err == nil {
						if pid, err := strconv.Atoi(strings.TrimSpace(string(data))); err == nil {
							_ = syscall.Kill(pid, syscall.SIGTERM)
						}
					}
				}
				if !joined {
					_ = command.Process.Signal(syscall.SIGTERM)
					select {
					case <-done:
					case <-time.After(3 * time.Second):
						_ = command.Process.Kill()
						<-done
					}
				}
			})
			deadline := time.Now().Add(3 * time.Second)
			for {
				if _, err := os.Stat(filepath.Join(fixture.root, "ready")); err == nil {
					break
				}
				select {
				case err := <-done:
					joined = true
					t.Fatalf("build exited before readiness: %v; %s", err, &output)
				default:
				}
				if time.Now().After(deadline) {
					t.Fatal("build never became ready")
				}
				time.Sleep(10 * time.Millisecond)
			}
			if err := command.Process.Signal(signal); err != nil {
				t.Fatal(err)
			}
			select {
			case err := <-done:
				joined = true
				var exitError *exec.ExitError
				if !errors.As(err, &exitError) || exitError.ExitCode() != 128+int(signal) {
					t.Fatalf("cancellation: %v; %s", err, &output)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("cancellation did not stop build promptly")
			}
			data, err := os.ReadFile(filepath.Join(fixture.root, "child-pid"))
			if err != nil {
				t.Fatal(err)
			}
			pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
			if err != nil {
				t.Fatal(err)
			}
			if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
				t.Errorf("build child was not reaped: %v", err)
			} else {
				childReaped = true
			}
			if _, err := os.Stat(filepath.Join(fixture.root, "stopped")); err != nil {
				t.Errorf("build child did not handle termination: %v", err)
			}
			if _, err := os.Stat(prefix); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("cancelled build created prefix: %v", err)
			}
			fixture.checkUntouched(t)
		})
	}
}

func TestInstallerPOSIXSyntax(t *testing.T) {
	if output, err := exec.Command("/bin/sh", "-n", "scripts/install.sh").CombinedOutput(); err != nil {
		t.Fatalf("shell syntax: %v; %s", err, output)
	}
}
