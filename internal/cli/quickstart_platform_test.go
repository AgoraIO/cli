package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func platformFixture(template string) map[string]string {
	files := map[string]string{"platform/env.example": "AGORA_APP_ID=\nAGORA_CUSTOMER_ID=\nAGORA_CUSTOMER_SECRET=\nUNRELATED=keep\n", "platform/README.md": "Platform app", "server/requirements.txt": "", "server/go.mod": "module rtc", "app/page.tsx": "", "env.local.example": "NEXT_PUBLIC_AGORA_APP_ID=\nNEXT_AGORA_APP_CERTIFICATE=\n", "server/.env.example": "AGORA_APP_ID=\nAGORA_APP_CERTIFICATE=\n"}
	switch template {
	case "go":
		files["platform/go.mod"] = "module platform"
		files["platform/Makefile"] = ""
	case "python":
		files["platform/server/pyproject.toml"] = ""
		files["platform/package.json"] = "{}"
	case "nextjs":
		files["platform/src/app/page.tsx"] = ""
		files["platform/package.json"] = "{}"
	}
	return files
}

func TestCLIPlatformQuickstartScenarios(t *testing.T) {
	for _, kind := range []string{"go", "python", "nextjs"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			home := t.TempDir()
			if kind == "go" {
				disableFixtureGoTelemetry(t, home)
			}
			repo := createLocalGitRepo(t, platformFixture(kind))
			api := newFakeCLIBFF()
			defer api.server.Close()
			project := buildFakeProject("Platform", "prj_platform", testPlatformAppID, "global")
			project.SignKey = nil
			api.projects[project.ProjectID] = &project
			persistSessionForIntegration(t, home)
			env := map[string]string{"AGORA_HOME": "", "XDG_CONFIG_HOME": home, "AGORA_API_BASE_URL": api.baseURL, quickstartRepoOverrideKey(kind): repo, "AGORA_CUSTOMER_ID": "customer", "AGORA_CUSTOMER_SECRET": "DO_NOT_PRINT_SECRET"}
			target := filepath.Join(root, "demo")
			result := runCLI(t, []string{"quickstart", "create", "demo", "--template", kind, "--scenario", "platform", "--project", project.ProjectID, "--dir", target, "--json"}, cliRunOptions{env: env, workdir: root})
			if result.exitCode != 0 {
				t.Fatal(result.stdout, result.stderr)
			}
			if strings.Contains(result.stdout+result.stderr, "DO_NOT_PRINT_SECRET") {
				t.Fatal(result.stdout, result.stderr)
			}
			lines := strings.Split(strings.TrimSpace(result.stdout), "\n")
			var envelope struct {
				Data struct {
					NextSteps []string `json:"nextSteps"`
				} `json:"data"`
			}
			if err := json.Unmarshal([]byte(lines[len(lines)-1]), &envelope); err != nil {
				t.Fatal(err)
			}
			if len(envelope.Data.NextSteps) == 0 || !strings.Contains(envelope.Data.NextSteps[0], filepath.Join(target, "platform")) {
				t.Fatalf("next steps must enter the nested Platform app: %v", envelope.Data.NextSteps)
			}
			name := ".env"
			if kind == "nextjs" {
				name = ".env.local"
			}
			path := filepath.Join(target, "platform", name)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(data), "DO_NOT_PRINT_SECRET") || strings.Contains(string(data), "CERTIFICATE") || strings.Contains(string(data), "NEXT_PUBLIC") {
				t.Fatal("incorrect credential layout")
			}
			if _, err := os.Stat(filepath.Join(target, "server", ".env")); !os.IsNotExist(err) {
				t.Fatal("root RTC env was written")
			}
			if runtime.GOOS != "windows" {
				info, err := os.Stat(path)
				if err != nil {
					t.Fatal(err)
				}
				if info.Mode().Perm() != 0o600 {
					t.Fatal("secret file permissions", info.Mode())
				}
			}
			for _, location := range []string{target, filepath.Join(target, "platform")} {
				result = runCLI(t, []string{"quickstart", "env", "write", location, "--scenario", "platform", "--json"}, cliRunOptions{env: env, workdir: root})
				if result.exitCode != 0 {
					t.Fatal(result.stdout, result.stderr)
				}
			}
			env["AGORA_CUSTOMER_SECRET"] = "replacement"
			result = runCLI(t, []string{"quickstart", "env", "write", target, "--scenario", "platform", "--json"}, cliRunOptions{env: env, workdir: root})
			if result.exitCode != 0 {
				t.Fatal(result.stdout, result.stderr)
			}
			data, err = os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(data), "DO_NOT_PRINT_SECRET") || strings.Contains(string(data), "replacement") {
				t.Fatal("existing user secret overwritten")
			}
			// Template-only ignores credentials and project lookups entirely.
			env["AGORA_API_BASE_URL"] = "http://127.0.0.1:1"
			env["XDG_CONFIG_HOME"] = t.TempDir()
			if kind == "go" {
				disableFixtureGoTelemetry(t, env["XDG_CONFIG_HOME"])
			}
			offline := filepath.Join(root, "offline")
			result = runCLI(t, []string{"quickstart", "create", "offline", "--template", kind, "--scenario", "platform", "--template-only", "--dir", offline, "--json"}, cliRunOptions{env: env, workdir: root})
			if result.exitCode != 0 {
				t.Fatal(result.stdout, result.stderr)
			}
			if _, err := os.Stat(filepath.Join(offline, "platform", name)); !os.IsNotExist(err) {
				t.Fatal("template-only wrote env")
			}
		})
	}
}

func TestPlatformMissingAndEscapingLayout(t *testing.T) {
	template, err := selectQuickstartDefinition("go", "platform")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := quickstartAppRoot(t.TempDir(), template); err == nil || !strings.Contains(err.Error(), "--ref main") {
		t.Fatal(err)
	}
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "platform")); err != nil {
		t.Skip("symlinks unavailable")
	}
	if _, err := quickstartAppRoot(root, template); err == nil {
		t.Fatal("accepted symlink escape")
	}
	if _, err := selectQuickstartDefinition("android", "platform"); err == nil {
		t.Fatal("Android platform accepted")
	}
}

func TestCLIPlatformInitSkipsRTCProvisioning(t *testing.T) {
	// Use Next.js so a Go runtime probe cannot start Go toolchain telemetry
	// under the temporary XDG_CONFIG_HOME on Linux. Provisioning is template-independent.
	t.Setenv("DO_NOT_TRACK", "1")
	home, root := t.TempDir(), t.TempDir()
	api := newFakeCLIBFF()
	defer api.server.Close()
	persistSessionForIntegration(t, home)
	repo := createLocalGitRepo(t, platformFixture("nextjs"))
	result := runCLI(t, []string{"init", "platform-demo", "--template", "nextjs", "--scenario", "platform", "--new-project", "--json"}, cliRunOptions{workdir: root, env: map[string]string{"AGORA_HOME": "", "XDG_CONFIG_HOME": home, "AGORA_API_BASE_URL": api.baseURL, "AGORA_QUICKSTART_NEXTJS_REPO_URL": repo}})
	if result.exitCode != 0 || !strings.Contains(result.stdout, `"enabledFeatures":[]`) {
		t.Fatal(result.stdout, result.stderr)
	}
	for _, r := range api.requests {
		if strings.Contains(r.Pathname, "uap-configs") || strings.Contains(r.Pathname, "rtm2-config") {
			t.Fatal("Platform init provisioned RTC/RTM", r.Pathname)
		}
	}
}

func TestCLIPlatformRefSelectionAndRTCDefault(t *testing.T) {
	root := t.TempDir()
	repo := createLocalGitRepo(t, map[string]string{"server/go.mod": "module rtc", "server/.env.example": "AGORA_APP_ID=\nAGORA_APP_CERTIFICATE=\n"})
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatal(err, string(out))
		}
	}
	git("tag", "v2")
	for name, content := range platformFixture("go") {
		path := filepath.Join(repo, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git("add", ".")
	git("-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-m", "Add platform")
	git("tag", "v3")
	env := map[string]string{"AGORA_HOME": t.TempDir(), "AGORA_QUICKSTART_GO_REPO_URL": repo, "AGORA_API_BASE_URL": "http://127.0.0.1:1"}
	for _, ref := range []string{"v2", "v3"} {
		result := runCLI(t, []string{"quickstart", "create", ref, "--template", "go", "--scenario", "platform", "--ref", ref, "--template-only", "--json"}, cliRunOptions{env: env, workdir: root})
		if ref == "v2" {
			if result.exitCode == 0 || !strings.Contains(result.stdout, "ENGINE_VERSION_UNSUPPORTED") {
				t.Fatal(result.stdout, result.stderr)
			}
		} else {
			if result.exitCode != 0 {
				t.Fatal(result.stdout, result.stderr)
			}
		}
	}
	result := runCLI(t, []string{"quickstart", "create", "rtc", "--template", "go", "--ref", "v2", "--template-only", "--json"}, cliRunOptions{env: env, workdir: root})
	if result.exitCode != 0 || !strings.Contains(result.stdout, `"scenario":"voice-agent"`) {
		t.Fatal(result.stdout, result.stderr)
	}
	selected, err := resolveQuickstartTemplateForPath(filepath.Join(root, "v3"), "go", "")
	if err != nil || selected.Scenario != "voice-agent" {
		t.Fatalf("mixed root default=%s err=%v", selected.Scenario, err)
	}
}

// Each Linux config home used by a real Go runtime probe needs its own mode
// file. GOTELEMETRY is a go env result, not a supported override variable.
func disableFixtureGoTelemetry(t *testing.T, home string) {
	t.Helper()
	if runtime.GOOS != "linux" {
		return
	}
	telemetryDir := filepath.Join(home, "go", "telemetry")
	if err := os.MkdirAll(telemetryDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(telemetryDir, "mode"), []byte("off\n"), 0600); err != nil {
		t.Fatal(err)
	}
	probe := exec.Command("go", "env", "GOTELEMETRY")
	probe.Env = helperEnv(os.Environ(), map[string]string{"XDG_CONFIG_HOME": home})
	if out, err := probe.CombinedOutput(); err != nil || strings.TrimSpace(string(out)) != "off" {
		t.Fatalf("test Go telemetry must be off: %s (%v)", out, err)
	}
}
