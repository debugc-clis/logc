package main

import (
	"context"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

func installPathSnippets(t *testing.T) map[string]string {
	t.Helper()
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	readmeBlock := regexp.MustCompile("(?m)^```(?:sh|bash)\\n(logc_bin=\\$\\(go env GOBIN\\)\\n[\\s\\S]*?)\\n```$").FindSubmatch(readme)
	if len(readmeBlock) != 2 {
		t.Fatal("README must contain a fenced PATH setup block starting with logc_bin=$(go env GOBIN)")
	}
	landing, err := os.ReadFile("index.html")
	if err != nil {
		t.Fatal(err)
	}
	landingBlock := regexp.MustCompile(`(?s)<pre\b[^>]*\bid="goPathSetup"[^>]*>(.*?)</pre>`).FindSubmatch(landing)
	if len(landingBlock) != 2 {
		t.Fatal("landing page must contain pre id=goPathSetup")
	}
	plain := html.UnescapeString(regexp.MustCompile(`<[^>]*>`).ReplaceAllString(string(landingBlock[1]), ""))
	start := strings.Index(plain, "logc_bin=$(go env GOBIN)")
	if start < 0 {
		t.Fatal("landing page PATH setup start missing")
	}
	snippets := map[string]string{
		"README":  strings.TrimSpace(string(readmeBlock[1])),
		"landing": strings.TrimSpace(plain[start:]),
	}
	if snippets["README"] != snippets["landing"] {
		t.Fatalf("PATH setup differs: README %q; landing %q", snippets["README"], snippets["landing"])
	}
	for name, snippet := range snippets {
		if !strings.HasSuffix(snippet, "command -v logc\nlogc version") {
			t.Fatalf("%s must resolve the binary before printing its version", name)
		}
		if regexp.MustCompile(`\beval\b`).MatchString(snippet) {
			t.Fatalf("%s must not evaluate Go environment values as shell code", name)
		}
	}
	return snippets
}

func TestInstallPathDocumentation(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("PATH setup is documented for Linux and macOS")
	}
	snippets := installPathSnippets(t)
	for _, scenario := range []string{"custom GOBIN with spaces", "single GOPATH", "multiple GOPATH", "default GOPATH", "stale binary", "literal shell characters"} {
		t.Run(scenario, func(t *testing.T) {
			for source, snippet := range snippets {
				t.Run(source, func(t *testing.T) {
					root := t.TempDir()
					home := filepath.Join(root, "home")
					toolsDir := filepath.Join(root, "tools")
					gopath := filepath.Join(root, "workspace with spaces")
					gobin := ""
					switch scenario {
					case "custom GOBIN with spaces", "stale binary":
						gobin = filepath.Join(root, "custom bin")
					case "multiple GOPATH":
						gopath += ":" + filepath.Join(root, "second workspace")
					case "default GOPATH":
						gopath = filepath.Join(home, "go")
					case "literal shell characters":
						gobin = filepath.Join(root, "bin 'quoted' ;$(printf INJECTED) `printf BAD` $HOME [glob]")
					}
					binDir := gobin
					if binDir == "" {
						binDir = filepath.Join(strings.Split(gopath, ":")[0], "bin")
					}
					for _, directory := range []string{home, toolsDir, binDir} {
						if err := os.MkdirAll(directory, 0755); err != nil {
							t.Fatal(err)
						}
					}
					write := func(path, contents string) {
						t.Helper()
						if err := os.WriteFile(path, []byte(contents), 0755); err != nil {
							t.Fatal(err)
						}
					}
					write(filepath.Join(toolsDir, "go"), `#!/bin/sh
[ "$#" -eq 2 ] && [ "$1" = env ] || exit 91
printf '%s\n' "$2" >> "$FIXTURE_CALLS"
case "$2" in
  GOBIN) printf '%s\n' "$FIXTURE_GOBIN" ;;
  GOPATH) printf '%s\n' "$FIXTURE_GOPATH" ;;
  *) exit 92 ;;
esac
`)
					write(filepath.Join(binDir, "logc"), `#!/bin/sh
[ "$#" -eq 1 ] && [ "$1" = version ] || exit 93
printf '%s\n' 'logc fixture (unix/test)'
`)
					if scenario == "stale binary" {
						write(filepath.Join(toolsDir, "logc"), "#!/bin/sh\nprintf '%s\\n' stale-binary\nexit 94\n")
					}
					config := filepath.Join(home, ".logc.conf")
					write(config, "[invalid configuration\nroot = /nonexistent/no-log-reads\n")
					calls := filepath.Join(root, "go-env-calls")
					environment := []string{"HOME=" + home, "PATH=" + toolsDir, "FIXTURE_GOBIN=" + gobin, "FIXTURE_GOPATH=" + gopath, "FIXTURE_CALLS=" + calls}
					if scenario != "stale binary" {
						before := exec.Command("/bin/sh", "-c", "command -v logc; logc version")
						before.Env = environment
						if output, err := before.CombinedOutput(); err == nil {
							t.Fatalf("fixture unexpectedly resolves logc before PATH setup: %s", output)
						}
					}
					ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					defer cancel()
					command := exec.CommandContext(ctx, "/bin/sh", "-eu", "-c", snippet+"\nprintf '%s\\n' \"$PATH\"")
					command.Env = environment
					command.Dir = root
					output, err := command.CombinedOutput()
					if err != nil {
						t.Fatalf("PATH setup: %v\n%s", err, output)
					}
					want := filepath.Join(binDir, "logc") + "\nlogc fixture (unix/test)\n" + binDir + ":" + toolsDir + "\n"
					if string(output) != want {
						t.Fatalf("output = %q, want %q", output, want)
					}
					queried, err := os.ReadFile(calls)
					if err != nil {
						t.Fatal(err)
					}
					wantQueries := "GOBIN\n"
					if gobin == "" {
						wantQueries += "GOPATH\n"
					}
					if string(queried) != wantQueries {
						t.Fatalf("go env queries = %q, want %q", queried, wantQueries)
					}
					contents, err := os.ReadFile(config)
					if err != nil || string(contents) != "[invalid configuration\nroot = /nonexistent/no-log-reads\n" {
						t.Fatalf("PATH setup changed configuration: %q, %v", contents, err)
					}
				})
			}
		})
	}
}
