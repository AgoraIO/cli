package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestEngineSelectionDefaultsAndOverrides(t *testing.T) {
	for _, tc := range []struct {
		name, region, flag, env, pref, ref, scenario, wantVersion, wantRef string
		fail                                                               bool
	}{
		{name: "global", region: "global", wantVersion: "3", wantRef: "main"},
		{name: "CN defaults V2", region: "cn", wantVersion: "2", wantRef: "v2"},
		{name: "CN overrides global V3 preference", region: "cn", pref: "3", wantVersion: "2", wantRef: "v2"},
		{name: "CN explicit V2", region: "cn", flag: "2", wantVersion: "2", wantRef: "v2"},
		{name: "CN environment V3", region: "cn", env: "3", fail: true},
		{name: "one-off legacy", region: "global", flag: "2", pref: "3", wantVersion: "2", wantRef: "v2"},
		{name: "environment", region: "global", env: "2", wantVersion: "2", wantRef: "v2"},
		{name: "flag beats env", region: "global", env: "2", flag: "3", wantVersion: "3", wantRef: "main"},
		{name: "saved preference", region: "global", pref: "2", wantVersion: "2", wantRef: "v2"},
		{name: "explicit V2 ref", region: "global", pref: "3", ref: "v2", wantVersion: "2", wantRef: "v2"},
		{name: "legacy V3 ref aliases main", region: "global", ref: "v3", wantVersion: "3", wantRef: "main"},
		{name: "invalid", region: "global", flag: "4", fail: true},
		{name: "CN explicit V3", region: "cn", flag: "3", fail: true},
		{name: "CN V3 ref", region: "cn", ref: "v3", fail: true},
		{name: "CN Platform", region: "cn", scenario: "platform", fail: true},
		{name: "Platform ignores saved V2", region: "global", pref: "2", scenario: "platform", wantVersion: "3", wantRef: "main"},
		{name: "Platform rejects env V2", region: "global", env: "2", scenario: "platform", fail: true},
		{name: "Platform rejects V2 ref", region: "global", ref: "v2", scenario: "platform", fail: true},
		{name: "V3 alias conflicts with V2", region: "global", ref: "v3", flag: "2", fail: true},
		{name: "legacy Platform", region: "global", flag: "2", scenario: "platform", fail: true},
		{name: "main is V3", region: "global", flag: "2", ref: "main", fail: true},
		{name: "conflict", region: "global", flag: "3", ref: "v2", fail: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := &App{env: map[string]string{"AGORA_ENGINE_VERSION": tc.env}, cfg: appConfig{EngineVersion: tc.pref}, rootEngineVersion: tc.flag}
			scenario := tc.scenario
			if scenario == "" {
				scenario = "voice-agent"
			}
			selection, err := a.selectEngine(quickstartTemplate{Scenario: scenario}, tc.ref, tc.region)
			if tc.fail {
				if err == nil {
					t.Fatal("expected rejection")
				}
				return
			}
			if err != nil || selection.EngineVersion != tc.wantVersion || selection.Ref != tc.wantRef {
				t.Fatalf("selection=%+v err=%v", selection, err)
			}
			if a.cfg.EngineVersion != tc.pref {
				t.Fatal("one-off override changed preference")
			}
		})
	}
}

func TestEngineExistingWorkspacePreserved(t *testing.T) {
	root := t.TempDir()
	a := &App{env: map[string]string{}, cfg: appConfig{EngineVersion: "3"}}
	template := quickstartTemplate{Scenario: "voice-agent"}
	unknown, err := a.checkExistingEngine(root, template, "global")
	if err != nil || unknown.EngineVersion != "" {
		t.Fatalf("must not guess legacy version: %+v %v", unknown, err)
	}
	legacy := engineSelection{EngineVersion: "2", Ref: "v2", Region: "global"}
	if err := writeEngineSelection(root, legacy); err != nil {
		t.Fatal(err)
	}
	selected, err := a.checkExistingEngine(root, template, "global")
	if err != nil || selected != legacy {
		t.Fatalf("changed legacy: %+v %v", selected, err)
	}
	a.rootEngineVersion = "3"
	if _, err := a.checkExistingEngine(root, template, "global"); err == nil {
		t.Fatal("env write must not upgrade app")
	}
	after, _, err := readEngineSelection(root)
	if err != nil || after != legacy {
		t.Fatal("metadata was changed")
	}
}

func TestEngineFirstChoiceInput(t *testing.T) {
	for _, tc := range []struct{ input, want string }{{"\n", "3"}, {"2\n", "2"}, {"3\n", "3"}} {
		var out bytes.Buffer
		got, err := promptEngineVersion(strings.NewReader(tc.input), &out)
		if err != nil || got != tc.want || !strings.Contains(out.String(), "recommended") {
			t.Fatalf("%q %v", got, err)
		}
	}
	if _, err := promptEngineVersion(strings.NewReader("4\n"), &bytes.Buffer{}); err == nil {
		t.Fatal("invalid choice accepted")
	}
}

func TestCLIEngineVersionBranchesAndJSON(t *testing.T) {
	root := t.TempDir()
	home := t.TempDir()
	repo := createLocalGitRepo(t, map[string]string{"env.local.example": "NEXT_PUBLIC_AGORA_APP_ID=\nNEXT_AGORA_APP_CERTIFICATE=\n", "app/page.tsx": "", "version.txt": "v3-main"})
	branch := exec.Command("git", "checkout", "-b", "v2")
	branch.Dir = repo
	if output, err := branch.CombinedOutput(); err != nil {
		t.Fatalf("%s %v", output, err)
	}
	if err := os.WriteFile(filepath.Join(repo, "version.txt"), []byte("v2-branch"), 0o600); err != nil {
		t.Fatal(err)
	}
	commit := exec.Command("git", "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-am", "V2 fixture")
	commit.Dir = repo
	if output, err := commit.CombinedOutput(); err != nil {
		t.Fatalf("%s %v", output, err)
	}
	env := map[string]string{"AGORA_HOME": home, "AGORA_QUICKSTART_NEXTJS_REPO_URL": repo, "DO_NOT_TRACK": "1"}
	for _, version := range []string{"3", "2"} {
		target := filepath.Join(root, "app"+version)
		args := []string{"quickstart", "create", "demo", "--template", "nextjs", "--template-only", "--dir", target, "--engine-version", version, "--json"}
		if version == "3" {
			args = append(args, "--ref", "v3")
		}
		result := runCLI(t, args, cliRunOptions{env: env, workdir: root})
		if result.exitCode != 0 {
			t.Fatal(result.stdout, result.stderr)
		}
		lines := strings.Split(strings.TrimSpace(result.stdout), "\n")
		terminals := 0
		for _, line := range lines {
			var row map[string]any
			if err := json.Unmarshal([]byte(line), &row); err != nil {
				t.Fatal("non-JSON stdout", line)
			}
			if _, ok := row["ok"]; ok {
				terminals++
			}
		}
		if terminals != 1 || !strings.Contains(lines[len(lines)-1], `"v2Command"`) || !strings.Contains(lines[len(lines)-1], `"engineVersion":"`+version+`"`) {
			t.Fatal(result.stdout)
		}
		marker, ok, err := readEngineSelection(target)
		if err != nil || !ok || marker.EngineVersion != version || (version == "3" && marker.Ref != "main") {
			t.Fatalf("%+v %v", marker, err)
		}
		data, err := os.ReadFile(filepath.Join(target, "version.txt"))
		if err != nil || !strings.HasPrefix(string(data), "v"+version) {
			t.Fatalf("wrong branch %s %v", data, err)
		}
	}
}

func TestCLIEngineConfigAndAPIGate(t *testing.T) {
	home := t.TempDir()
	root := t.TempDir()
	env := map[string]string{"AGORA_HOME": home, "DO_NOT_TRACK": "1"}
	set := runCLI(t, []string{"config", "update", "--engine-version", "2", "--json"}, cliRunOptions{env: env, workdir: root})
	if set.exitCode != 0 || !strings.Contains(set.stdout, `"engineVersion":"2"`) {
		t.Fatal(set.stdout, set.stderr)
	}
	blocked := runCLI(t, []string{"convoai", "agent", "list", "--dry-run", "--engine-version", "2", "--json"}, cliRunOptions{env: env, workdir: root})
	if blocked.exitCode != 1 || !strings.Contains(blocked.stdout, "ENGINE_VERSION_UNSUPPORTED") {
		t.Fatal(blocked.stdout, blocked.stderr)
	}
	allowed := runCLI(t, []string{"convoai", "agent", "list", "--dry-run", "--engine-version", "3", "--json"}, cliRunOptions{env: env, workdir: root})
	if allowed.exitCode != 0 {
		t.Fatal(allowed.stdout, allowed.stderr)
	}
	get := runCLI(t, []string{"config", "get", "--json"}, cliRunOptions{env: env, workdir: root})
	if !strings.Contains(get.stdout, `"engineVersion":"2"`) {
		t.Fatal("override changed default", get.stdout)
	}
	if err := saveContext(env, projectContext{CurrentRegion: regionCN}); err != nil {
		t.Fatal(err)
	}
	cn := runCLI(t, []string{"convoai", "agent", "list", "--dry-run", "--engine-version", "3", "--json"}, cliRunOptions{env: env, workdir: root})
	if cn.exitCode != 1 || !strings.Contains(cn.stdout, "ENGINE_VERSION_UNSUPPORTED") {
		t.Fatal(cn.stdout, cn.stderr)
	}
}

func TestCLIEngineInitRemembersDefaultAndPreservesOverride(t *testing.T) {
	home, root := t.TempDir(), t.TempDir()
	api := newFakeCLIBFF()
	defer api.server.Close()
	persistSessionForIntegration(t, home)
	repo := createLocalGitRepo(t, platformFixture("nextjs"))
	branch := exec.Command("git", "branch", "v2")
	branch.Dir = repo
	if output, err := branch.CombinedOutput(); err != nil {
		t.Fatalf("%s %v", output, err)
	}
	env := map[string]string{"AGORA_HOME": "", "XDG_CONFIG_HOME": home, "AGORA_API_BASE_URL": api.baseURL, "AGORA_QUICKSTART_NEXTJS_REPO_URL": repo, "DO_NOT_TRACK": "1"}
	for i, extra := range [][]string{nil, {"--engine-version", "2"}} {
		args := []string{"init", fmt.Sprintf("app%d", i), "--template", "nextjs", "--json"}
		args = append(args, extra...)
		result := runCLI(t, args, cliRunOptions{env: env, workdir: root})
		if result.exitCode != 0 {
			t.Fatal(result.stdout, result.stderr)
		}
		if strings.Contains(result.stderr, "Press Enter") {
			t.Fatal("noninteractive prompt")
		}
	}
	config := runCLI(t, []string{"config", "get", "--json"}, cliRunOptions{env: env, workdir: root})
	if !strings.Contains(config.stdout, `"engineVersion":"3"`) {
		t.Fatal("V2 override changed remembered V3 default", config.stdout)
	}
	old, _, err := readEngineSelection(filepath.Join(root, "app0"))
	if err != nil || old.EngineVersion != "3" {
		t.Fatalf("%+v %v", old, err)
	}
	legacy, _, err := readEngineSelection(filepath.Join(root, "app1"))
	if err != nil || legacy.EngineVersion != "2" {
		t.Fatalf("%+v %v", legacy, err)
	}
}

func TestCLIEngineFailureStillReportsSelection(t *testing.T) {
	root := t.TempDir()
	repo := createLocalGitRepo(t, platformFixture("nextjs"))
	result := runCLI(t, []string{"quickstart", "create", "missing", "--template", "nextjs", "--template-only", "--ref", "does-not-exist", "--json"}, cliRunOptions{env: map[string]string{"AGORA_HOME": t.TempDir(), "AGORA_QUICKSTART_NEXTJS_REPO_URL": repo, "DO_NOT_TRACK": "1"}, workdir: root})
	if result.exitCode == 0 || !strings.Contains(result.stdout, `"engine:selected"`) || !strings.Contains(result.stdout, `"v2Command"`) {
		t.Fatal(result.stdout, result.stderr)
	}
	lines := strings.Split(strings.TrimSpace(result.stdout), "\n")
	for _, line := range lines {
		var value map[string]any
		if err := json.Unmarshal([]byte(line), &value); err != nil {
			t.Fatal(err)
		}
	}
	if !strings.Contains(lines[len(lines)-1], `"ok":false`) {
		t.Fatal("terminal envelope must remain last")
	}
}

func TestCLIUnsupportedRegionStopsBeforeScaffoldOrProjectMutation(t *testing.T) {
	root, home := t.TempDir(), t.TempDir()
	env := map[string]string{"AGORA_HOME": home, "DO_NOT_TRACK": "1", "AGORA_API_BASE_URL": "http://127.0.0.1:1"}
	if err := saveContext(env, projectContext{CurrentRegion: regionCN}); err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"go", "python", "nextjs", "android"} {
		for _, version := range []string{"3"} {
			name := kind + version
			for _, args := range [][]string{
				{"init", name, "--template", kind, "--engine-version", version, "--new-project", "--json"},
				{"quickstart", "create", name, "--template", kind, "--engine-version", version, "--template-only", "--json"},
			} {
				result := runCLI(t, args, cliRunOptions{env: env, workdir: root})
				if result.exitCode != 1 || !strings.Contains(result.stdout, "ENGINE_VERSION_UNSUPPORTED") {
					t.Fatal(result.stdout, result.stderr)
				}
				if _, err := os.Stat(filepath.Join(root, name)); !os.IsNotExist(err) {
					t.Fatalf("created scaffold: %s %v", name, err)
				}
			}
		}
	}
	a := &App{env: env}
	if selection, err := a.checkExistingEngine(root, quickstartTemplate{Scenario: "voice-agent"}, regionCN); err != nil || selection.EngineVersion != "" {
		t.Fatalf("legacy credential refresh must not infer version: %+v %v", selection, err)
	}
}

func TestEngineCNHelpGuidance(t *testing.T) {
	for _, link := range []string{"", "https://example.com/approved-setup"} {
		err := engineCNErrorWithHelp(link)
		message := err.Error()
		if strings.Contains(message, "owners") || strings.Contains(message, "team") || !strings.Contains(message, "v3 is available only for global Console projects. Use --engine-version 2 for this project.") {
			t.Fatal(message)
		}
		if link != "" && strings.Count(message, link) != 1 {
			t.Fatal(message)
		}
		if link == "" && strings.Contains(message, "Supported setup guidance") {
			t.Fatal(message)
		}
	}
}

func TestCLICNDefaultsToV2Scaffold(t *testing.T) {
	repo := createLocalGitRepo(t, map[string]string{"env.local.example": "NEXT_PUBLIC_AGORA_APP_ID=\nNEXT_AGORA_APP_CERTIFICATE=\nAGORA_AREA=US\nLLM_API_KEY=\nTTS_API_KEY=\n", "app/page.tsx": "// app", "version.txt": "3"})
	cmd := exec.Command("git", "checkout", "-b", "v2")
	cmd.Dir = repo
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v", out, err)
	}
	if err := os.WriteFile(filepath.Join(repo, "version.txt"), []byte("2"), 0600); err != nil {
		t.Fatal(err)
	}
	cmd = exec.Command("git", "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-am", "v2 fixture")
	cmd.Dir = repo
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v", out, err)
	}
	for _, operation := range []string{"init", "create"} {
		t.Run(operation, func(t *testing.T) {
			home, root := t.TempDir(), t.TempDir()
			api := newFakeCLIBFF()
			defer api.server.Close()
			persistSessionForIntegration(t, home)
			p := buildFakeProject("Existing CN", "prj_cn", "app_cn", "cn")
			api.projects[p.ProjectID] = &p
			env := map[string]string{"AGORA_HOME": "", "XDG_CONFIG_HOME": home, "AGORA_API_BASE_URL": api.baseURL, "AGORA_QUICKSTART_NEXTJS_REPO_URL": repo, "DO_NOT_TRACK": "1", "AGORA_ENGINE_VERSION": ""}
			if err := saveContext(env, projectContext{CurrentRegion: regionCN}); err != nil {
				t.Fatal(err)
			}
			res := runCLI(t, []string{"config", "update", "--engine-version", "3", "--json"}, cliRunOptions{env: env})
			if res.exitCode != 0 {
				t.Fatal(res)
			}
			target := filepath.Join(root, "demo")
			args := []string{"init", "demo"}
			if operation == "create" {
				args = []string{"quickstart", "create", "demo"}
			}
			args = append(args, "--template", "nextjs", "--project", "prj_cn", "--dir", target, "--json")
			res = runCLI(t, args, cliRunOptions{env: env, workdir: root})
			if res.exitCode != 0 {
				t.Fatalf("CN v2 failed: %+v", res)
			}
			if !strings.Contains(res.stdout, "credentials-required") || !strings.Contains(res.stdout, "LLM_API_KEY") || !strings.Contains(res.stdout, "TTS_API_KEY") {
				t.Fatalf("missing CN setup guidance: %s", res.stdout)
			}
			seeded, err := os.ReadFile(filepath.Join(target, ".env.local"))
			if err != nil || !strings.Contains(string(seeded), "AGORA_AREA=CN") {
				t.Fatalf("missing CN area: %s %v", seeded, err)
			}
			selected, found, err := readEngineSelection(target)
			if err != nil || !found || selected.EngineVersion != "2" || selected.Ref != "v2" || selected.Region != regionCN {
				t.Fatalf("wrong selection: %+v %v", selected, err)
			}
			content, err := os.ReadFile(filepath.Join(target, "version.txt"))
			if err != nil || string(content) != "2" {
				t.Fatalf("wrong branch %s %v", content, err)
			}
			for _, line := range strings.Split(strings.TrimSpace(res.stdout), "\n") {
				var row map[string]any
				if err := json.Unmarshal([]byte(line), &row); err != nil {
					t.Fatalf("nonJSON stdout: %s", line)
				}
			}
			res = runCLI(t, []string{"config", "get", "--json"}, cliRunOptions{env: env})
			if !strings.Contains(res.stdout, `"engineVersion":"3"`) {
				t.Fatalf("CN modified global preference: %+v", res)
			}
		})
	}
}

func TestCLIDirectAPIEngineScope(t *testing.T) {
	home, root := t.TempDir(), t.TempDir()
	env := map[string]string{"AGORA_HOME": home, "DO_NOT_TRACK": "1", "AGORA_ENGINE_VERSION": ""}
	res := runCLI(t, []string{"config", "update", "--engine-version", "2", "--json"}, cliRunOptions{env: env, workdir: root})
	if res.exitCode != 0 {
		t.Fatal(res)
	}
	base := []string{"convoai", "agent", "list", "--dry-run", "--json"}
	for _, args := range [][]string{base, append(append([]string{}, base...), "--app-id", testPlatformAppID), append(append([]string{}, base...), "--project", "some-project")} {
		res = runCLI(t, args, cliRunOptions{env: env, workdir: root})
		if res.exitCode != 0 {
			t.Fatalf("saved preference blocked direct API: %+v", res)
		}
	}
	env["AGORA_ENGINE_VERSION"] = "2"
	res = runCLI(t, base, cliRunOptions{env: env, workdir: root})
	if res.exitCode != 1 || !strings.Contains(res.stdout, "ENGINE_VERSION_UNSUPPORTED") {
		t.Fatalf("explicit env2 notblocked: %+v", res)
	}
	env["AGORA_ENGINE_VERSION"] = ""
	if err := writeEngineSelection(root, engineSelection{EngineVersion: "2", Ref: "v2", Region: regionGlobal}); err != nil {
		t.Fatal(err)
	}
	res = runCLI(t, base, cliRunOptions{env: env, workdir: root})
	if res.exitCode != 1 || !strings.Contains(res.stdout, "ENGINE_VERSION_UNSUPPORTED") {
		t.Fatalf("recorded2 notblocked: %+v", res)
	}
	res = runCLI(t, append(append([]string{}, base...), "--app-id", testPlatformAppID), cliRunOptions{env: env, workdir: root})
	if res.exitCode != 0 {
		t.Fatalf("explicit resource inherited unrelated workspace: %+v", res)
	}
	selected, found, err := readEngineSelection(root)
	if err != nil || !found || selected.EngineVersion != "2" {
		t.Fatal("direct request changed workspace", err)
	}
	res = runCLI(t, []string{"config", "get", "--json"}, cliRunOptions{env: env, workdir: root})
	if !strings.Contains(res.stdout, `"engineVersion":"2"`) {
		t.Fatalf("changed preference: %+v", res)
	}
}

func TestCLICNScenarioSpecificErrors(t *testing.T) {
	root, home := t.TempDir(), t.TempDir()
	env := map[string]string{"AGORA_HOME": home, "DO_NOT_TRACK": "1", "AGORA_ENGINE_VERSION": "", "AGORA_API_BASE_URL": "http://127.0.0.1:1"}
	if err := saveContext(env, projectContext{CurrentRegion: regionCN}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		args  []string
		voice bool
	}{
		{"direct", []string{"convoai", "agent", "list", "--dry-run", "--json"}, false},
		{"platform", []string{"quickstart", "create", "demo", "--template", "go", "--scenario", "platform", "--template-only", "--json"}, false},
		{"voice", []string{"quickstart", "create", "demo", "--template", "go", "--engine-version", "3", "--template-only", "--json"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := runCLI(t, tc.args, cliRunOptions{env: env, workdir: root})
			if res.exitCode != 1 || !strings.Contains(res.stdout, "ENGINE_VERSION_UNSUPPORTED") {
				t.Fatalf("wrong rejection: %+v", res)
			}
			if strings.Contains(res.stdout, "Use --engine-version 2") != tc.voice {
				t.Fatalf("misleading advice: %+v", res)
			}
		})
	}
}
