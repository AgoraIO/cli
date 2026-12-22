package cli

import (
	"maps"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAnalyticsEngineVersionBoundary(t *testing.T) {
	a := analyticsTestApp(t, "http://127.0.0.1:1")
	op := a.beginAnalytics("init", "shell")
	event := func(value any) analyticsEvent {
		props := maps.Clone(op.properties)
		props["engine_version"] = value
		return analyticsEvent{Event: "cli_init_completed", EventID: analyticsUUID(), OperationID: op.id, DistinctID: op.distinctID, Timestamp: time.Now().UTC(), Properties: props}
	}
	for _, version := range []string{"2", "3"} {
		if !validAnalyticsEvent(event(version)) {
			t.Fatal("valid engine rejected", version)
		}
	}
	for _, value := range []any{"", "v3", "4", "private-secret", 2, 3, true, nil, "https://secret.example"} {
		if validAnalyticsEvent(event(value)) {
			t.Fatalf("invalid value accepted: %#v", value)
		}
	}
	omitted := event("2")
	delete(omitted.Properties, "engine_version")
	if !validAnalyticsEvent(omitted) {
		t.Fatal("optional engine required")
	}
	for _, value := range []string{"", "4", "private-secret"} {
		op.setEngineVersion(value)
		if _, found := op.properties["engine_version"]; found {
			t.Fatal("setter emitted invalid engine")
		}
	}
	unrelated := a.beginAnalytics("recipes list", "shell")
	unrelated.setEngineVersion("3")
	if _, found := unrelated.properties["engine_version"]; found {
		t.Fatal("non-init inferred engine")
	}
}

func TestAnalyticsEngineVersionDelivered(t *testing.T) {
	for _, mode := range []string{"full", "aggregate"} {
		for _, version := range []string{"2", "3"} {
			t.Run(mode+version, func(t *testing.T) {
				collector, read := analyticsRecorder(t)
				a := analyticsTestApp(t, collector.URL)
				if mode == "aggregate" {
					setAnalyticsTestRegion(t, a, regionCN)
					a.env["AGORA_TELEMETRY_CN_MODE"] = "aggregate"
					a.env["AGORA_TELEMETRY_CN_URL"] = collector.URL
				}
				op := a.beginAnalytics("init", "mcp")
				if op == nil {
					t.Fatal("telemetry notactive")
				}
				op.startInit("", "")
				op.setEngineVersion(version)
				op.finish(nil)
				events := waitAnalytics(t, read, func(events []analyticsEvent) bool {
					for _, e := range events {
						if e.Event == "cli_init_completed" {
							return true
						}
					}
					return false
				})
				for _, e := range events {
					if e.Event == "cli_init_completed" && e.Properties["engine_version"] != version {
						t.Fatalf("sender lost version: %+v", e)
					}
				}
			})
		}
	}
}

func TestCLIRecipeEngineAnalytics(t *testing.T) {
	catalog := recipeEngineFixture(t, recipeEngineVariants())
	for _, channel := range []string{"cli", "mcp"} {
		for _, version := range []string{"2", "3"} {
			t.Run(channel+version, func(t *testing.T) {
				collector, read := analyticsRecorder(t)
				home, root := t.TempDir(), t.TempDir()
				api := newFakeCLIBFF()
				defer api.server.Close()
				persistSessionForIntegration(t, home)
				p := buildFakeProject("Existing", "prj_0001", "app_0001", "global")
				api.projects[p.ProjectID] = &p
				env := map[string]string{"AGORA_HOME": "", "XDG_CONFIG_HOME": home, "AGORA_API_BASE_URL": api.baseURL, "AGORA_RECIPES_BASE_URL": catalog, "AGORA_TELEMETRY_URL": collector.URL, "DO_NOT_TRACK": "", "AGORA_TELEMETRY_ENABLED": "1", "AGORA_SENTRY_ENABLED": "1", "AGORA_ENGINE_VERSION": ""}
				res := runCLI(t, []string{"telemetry", "enable", "--json"}, cliRunOptions{env: env})
				if res.exitCode != 0 {
					t.Fatal(res)
				}
				target := filepath.Join(root, "demo")
				if channel == "cli" {
					res = runCLI(t, []string{"init", "demo", "--recipe", "versioned", "--engine-version", version, "--project", "prj_0001", "--dir", target, "--json"}, cliRunOptions{env: env, workdir: root})
					if res.exitCode != 0 {
						t.Fatalf("%+v", res)
					}
				} else {
					t.Chdir(root)
					for key, value := range env {
						t.Setenv(key, value)
					}
					a, err := NewApp()
					if err != nil {
						t.Fatal(err)
					}
					_, err = a.callMCPTool("agora.init", map[string]any{"name": "demo", "recipe": "versioned", "engineVersion": version, "project": "prj_0001", "dir": target}, nil)
					if err != nil {
						t.Fatal(err)
					}
				}
				events := waitAnalytics(t, read, func(events []analyticsEvent) bool {
					for _, e := range events {
						if e.Event == "cli_init_completed" {
							return true
						}
					}
					return false
				})
				for _, e := range events {
					if e.Event == "cli_init_completed" && (e.Properties["engine_version"] != version || e.Properties["outcome"] != "success") {
						t.Fatalf("wrong completion: %+v", e)
					}
					for _, value := range e.Properties {
						if text, ok := value.(string); ok && strings.Contains(text, root) {
							t.Fatal("path leaked")
						}
					}
				}
			})
		}
	}
}

func TestCLIQuickstartEngineAnalytics(t *testing.T) {
	repo := createLocalGitRepo(t, map[string]string{"env.local.example": "NEXT_PUBLIC_AGORA_APP_ID=\nNEXT_AGORA_APP_CERTIFICATE=\n", "app/page.tsx": "// voice agent"})
	cmd := exec.Command("git", "branch", "v2")
	cmd.Dir = repo
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v", out, err)
	}
	for _, channel := range []string{"cli", "mcp"} {
		for _, version := range []string{"2", "3"} {
			t.Run(channel+version, func(t *testing.T) {
				collector, read := analyticsRecorder(t)
				home, root := t.TempDir(), t.TempDir()
				api := newFakeCLIBFF()
				defer api.server.Close()
				persistSessionForIntegration(t, home)
				p := buildFakeProject("Existing", "prj_0001", "app_0001", "global")
				api.projects[p.ProjectID] = &p
				env := map[string]string{"AGORA_HOME": "", "XDG_CONFIG_HOME": home, "AGORA_API_BASE_URL": api.baseURL, "AGORA_QUICKSTART_NEXTJS_REPO_URL": repo, "AGORA_TELEMETRY_URL": collector.URL, "DO_NOT_TRACK": "", "AGORA_TELEMETRY_ENABLED": "1", "AGORA_SENTRY_ENABLED": "1", "AGORA_ENGINE_VERSION": ""}
				res := runCLI(t, []string{"telemetry", "enable", "--json"}, cliRunOptions{env: env})
				if res.exitCode != 0 {
					t.Fatal(res)
				}
				target := filepath.Join(root, "demo")
				if channel == "cli" {
					res = runCLI(t, []string{"init", "demo", "--template", "nextjs", "--engine-version", version, "--project", "prj_0001", "--dir", target, "--json"}, cliRunOptions{env: env, workdir: root})
					if res.exitCode != 0 {
						t.Fatalf("%+v", res)
					}
				} else {
					t.Chdir(root)
					for key, value := range env {
						t.Setenv(key, value)
					}
					a, err := NewApp()
					if err != nil {
						t.Fatal(err)
					}
					_, err = a.callMCPTool("agora.init", map[string]any{"name": "demo", "template": "nextjs", "engineVersion": version, "project": "prj_0001", "dir": target}, nil)
					if err != nil {
						t.Fatal(err)
					}
				}
				events := waitAnalytics(t, read, func(events []analyticsEvent) bool {
					for _, e := range events {
						if e.Event == "cli_init_completed" {
							return true
						}
					}
					return false
				})
				for _, e := range events {
					if e.Event == "cli_init_completed" && (e.Properties["engine_version"] != version || e.Properties["outcome"] != "success") {
						t.Fatalf("wrong completion: %+v", e)
					}
					for _, value := range e.Properties {
						if text, ok := value.(string); ok && strings.Contains(text, root) {
							t.Fatal("path leaked")
						}
					}
				}
			})
		}
	}
}
