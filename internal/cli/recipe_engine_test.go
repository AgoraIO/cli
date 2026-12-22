package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func recipeEngineFixture(t *testing.T, versions any) string {
	t.Helper()
	repo := createLocalGitRepo(t, map[string]string{"version.txt": "3", "server/.env.example": "AGORA_APP_ID=\nAGORA_APP_CERTIFICATE=\nAGORA_AREA=US\nLLM_API_KEY=keep-llm\nTTS_API_KEY=keep-tts\n", "legacy/.env.example": "AGORA_APP_ID=\nAGORA_APP_CERTIFICATE=\nAGORA_AREA=US\nLLM_API_KEY=keep-llm\nTTS_API_KEY=keep-tts\n"})
	for _, args := range [][]string{{"checkout", "-b", "v2"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git: %s %v", out, err)
		}
	}
	if err := os.WriteFile(filepath.Join(repo, "version.txt"), []byte("2"), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-am", "v2 fixture")
	cmd.Dir = repo
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git: %s %v", out, err)
	}
	config := map[string]any{"projectType": "python", "env": map[string]any{"examplePath": "server/.env.example", "targetPath": "server/.env", "appIdKey": "AGORA_APP_ID", "appCertificateKey": "AGORA_APP_CERTIFICATE"}, "installCommand": "echo install3", "runCommand": "echo run3"}
	if versions != nil {
		config["engineVersions"] = versions
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"schemaVersion": 1, "recipe": map[string]any{"slug": "versioned", "title": "Versioned", "mainRepoUrl": repo, "recipeUrl": "https://recipes.agora.io/recipes/versioned", "recipeRawUrl": "https://example.com/RECIPE.md", "primaryPrompt": "Follow recipe", "type": "ai", "official": true, "cli": config}})
	}))
	t.Cleanup(server.Close)
	return server.URL + "/api/v1"
}

func recipeEngineVariants() map[string]any {
	return map[string]any{"3": map[string]any{"ref": "main"}, "2": map[string]any{"ref": "v2", "env": map[string]any{"examplePath": "legacy/.env.example", "targetPath": "legacy/.env", "appIdKey": "AGORA_APP_ID", "appCertificateKey": "AGORA_APP_CERTIFICATE"}, "installCommand": "echo install2", "runCommand": "echo run2"}}
}

func TestCLIRecipeEngineBranches(t *testing.T) {
	catalog := recipeEngineFixture(t, recipeEngineVariants())
	for _, tc := range []struct {
		name, version, saved, envVersion, region string
		flags                                    []string
	}{
		{name: "default", version: "3"},
		{name: "CN ignores global default", version: "2", saved: "3", region: "cn"},
		{name: "explicit2", version: "2", flags: []string{"--engine-version", "2"}},
		{name: "env2", version: "2", envVersion: "2"},
		{name: "flag overrides env", version: "3", envVersion: "2", flags: []string{"--engine-version", "3"}},
		{name: "saved2", version: "2", saved: "2"},
		{name: "ref overrides saved", version: "3", saved: "2", flags: []string{"--ref", "main"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home, root := t.TempDir(), t.TempDir()
			api := newFakeCLIBFF()
			defer api.server.Close()
			persistSessionForIntegration(t, home)
			region := tc.region
			if region == "" {
				region = "global"
			}
			p := buildFakeProject("Existing", "prj_0001", "app_0001", region)
			api.projects[p.ProjectID] = &p
			env := map[string]string{"AGORA_HOME": "", "XDG_CONFIG_HOME": home, "AGORA_API_BASE_URL": api.baseURL, "AGORA_RECIPES_BASE_URL": catalog, "DO_NOT_TRACK": "1", "AGORA_ENGINE_VERSION": ""}
			if err := saveContext(env, projectContext{CurrentRegion: region}); err != nil {
				t.Fatal(err)
			}
			if tc.saved != "" {
				res := runCLI(t, []string{"config", "update", "--engine-version", tc.saved, "--json"}, cliRunOptions{env: env})
				if res.exitCode != 0 {
					t.Fatal(res)
				}
			}
			env["AGORA_ENGINE_VERSION"] = tc.envVersion
			target := filepath.Join(root, "demo")
			args := []string{"init", "demo", "--recipe", "versioned", "--project", "prj_0001", "--dir", target, "--json"}
			args = append(args, tc.flags...)
			res := runCLI(t, args, cliRunOptions{env: env, workdir: root})
			if res.exitCode != 0 {
				t.Fatalf("%+v", res)
			}
			for _, line := range strings.Split(strings.TrimSpace(res.stdout), "\n") {
				var obj map[string]any
				if err := json.Unmarshal([]byte(line), &obj); err != nil {
					t.Fatalf("nonJSON output: %s", line)
				}
			}
			if !strings.Contains(res.stdout, `"engineVersion":"`+tc.version+`"`) {
				t.Fatal(res.stdout)
			}
			got, err := os.ReadFile(filepath.Join(target, "version.txt"))
			if err != nil || string(got) != tc.version {
				t.Fatalf("branch: %s %v", got, err)
			}
			selected, found, err := readEngineSelection(target)
			if err != nil || !found || selected.EngineVersion != tc.version {
				t.Fatalf("metadata: %+v %v", selected, err)
			}
			dir := "server"
			if tc.version == "2" {
				dir = "legacy"
			}
			body, err := os.ReadFile(filepath.Join(target, dir, ".env"))
			if err != nil || !strings.Contains(string(body), "app_0001") {
				t.Fatalf("env: %s %v", body, err)
			}
			if region == regionCN && (!strings.Contains(string(body), "AGORA_AREA=CN") || !strings.Contains(string(body), "LLM_API_KEY=keep-llm") || !strings.Contains(string(body), "TTS_API_KEY=keep-tts")) {
				t.Fatalf("CN recipe env wrong: %s", body)
			}
			if !strings.Contains(res.stdout, "echo install"+tc.version) || !strings.Contains(res.stdout, "echo run"+tc.version) {
				t.Fatal(res.stdout)
			}
			if tc.saved != "" {
				res = runCLI(t, []string{"config", "get", "--json"}, cliRunOptions{env: env})
				if !strings.Contains(res.stdout, `"engineVersion":"`+tc.saved+`"`) {
					t.Fatalf("saved default changed: %s", res.stdout)
				}
			}
		})
	}
}

func TestCLIRecipeEngineRejectsBeforeMutation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		variants any
		flags    []string
	}{
		{"legacy explicit", nil, []string{"--engine-version", "3"}},
		{"conflicting ref", recipeEngineVariants(), []string{"--engine-version", "2", "--ref", "main"}},
		{"unknown ref", recipeEngineVariants(), []string{"--ref", "unverified"}},
		{"unsupported version", map[string]any{"3": map[string]any{"ref": "main"}}, []string{"--engine-version", "2"}},
		{"malformed path", map[string]any{"3": map[string]any{"ref": "main", "env": map[string]any{"examplePath": "../escape", "targetPath": ".env", "appIdKey": "AGORA_APP_ID", "appCertificateKey": "AGORA_APP_CERTIFICATE"}}}, nil},
		{"invalid major", map[string]any{"4": map[string]any{"ref": "main"}}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home, root := t.TempDir(), t.TempDir()
			api := newFakeCLIBFF()
			defer api.server.Close()
			persistSessionForIntegration(t, home)
			env := map[string]string{"AGORA_HOME": "", "XDG_CONFIG_HOME": home, "AGORA_API_BASE_URL": api.baseURL, "AGORA_RECIPES_BASE_URL": recipeEngineFixture(t, tc.variants), "DO_NOT_TRACK": "1", "AGORA_ENGINE_VERSION": ""}
			target := filepath.Join(root, "demo")
			args := []string{"init", "demo", "--recipe", "versioned", "--new-project", "--dir", target, "--json"}
			args = append(args, tc.flags...)
			res := runCLI(t, args, cliRunOptions{env: env, workdir: root})
			if res.exitCode == 0 {
				t.Fatalf("unexpected success: %+v", res)
			}
			if _, err := os.Stat(target); !os.IsNotExist(err) {
				t.Fatalf("target created: %v", err)
			}
			api.mu.Lock()
			defer api.mu.Unlock()
			for _, r := range api.requests {
				if r.Method != http.MethodGet {
					t.Fatalf("mutated project: %+v", r)
				}
			}
		})
	}
}

func TestRecipeEngineCNAndLegacy(t *testing.T) {
	var recipe recipeDetail
	raw := `{"type":"ai","cli":{"projectType":"python","env":{"examplePath":"server/.env.example","targetPath":"server/.env","appIdKey":"AGORA_APP_ID","appCertificateKey":"AGORA_APP_CERTIFICATE"},"engineVersions":{"2":{"ref":"v2"},"3":{"ref":"main"}}}}`
	if err := json.Unmarshal([]byte(raw), &recipe); err != nil {
		t.Fatal(err)
	}
	app := &App{env: map[string]string{}}
	for _, version := range []string{"2", "3"} {
		app.rootEngineVersion = version
		_, selected, err := app.selectRecipeEngine(recipe, "", regionCN)
		if version == "3" && err == nil {
			t.Fatal("CN v3 accepted")
		}
		if version == "2" && (err != nil || selected.EngineVersion != "2") {
			t.Fatalf("CN v2 rejected: %+v %v", selected, err)
		}
	}
	app.rootEngineVersion = ""
	recipe.CLI.EngineVersions = nil
	app.cfg.EngineVersion = "3"
	selected, engine, err := app.selectRecipeEngine(recipe, "", regionGlobal)
	if err != nil || engine.EngineVersion != "" || selected.CLI.Env.TargetPath != "server/.env" {
		t.Fatalf("legacy changed: %+v %v", engine, err)
	}
}

func TestMCPRecipeEngineBranches(t *testing.T) {
	catalog := recipeEngineFixture(t, recipeEngineVariants())
	home, root := t.TempDir(), t.TempDir()
	api := newFakeCLIBFF()
	defer api.server.Close()
	persistSessionForIntegration(t, home)
	p := buildFakeProject("Existing", "prj_0001", "app_0001", "global")
	api.projects[p.ProjectID] = &p
	t.Chdir(root)
	for key, value := range map[string]string{"AGORA_HOME": "", "XDG_CONFIG_HOME": home, "AGORA_API_BASE_URL": api.baseURL, "AGORA_RECIPES_BASE_URL": catalog, "DO_NOT_TRACK": "1", "AGORA_ENGINE_VERSION": ""} {
		t.Setenv(key, value)
	}
	app, err := NewApp()
	if err != nil {
		t.Fatal(err)
	}
	for _, version := range []string{"2", "3"} {
		ref := "main"
		if version == "2" {
			ref = "v2"
		}
		target := filepath.Join(root, "demo"+version)
		result, err := app.callMCPTool("agora.init", map[string]any{"name": "demo" + version, "recipe": "versioned", "project": "prj_0001", "dir": target, "engineVersion": version, "ref": ref}, nil)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := json.Marshal(result)
		if err != nil || !strings.Contains(string(raw), `"engineVersion":"`+version+`"`) {
			t.Fatalf("%s %v", raw, err)
		}
		got, err := os.ReadFile(filepath.Join(target, "version.txt"))
		if err != nil || string(got) != version {
			t.Fatalf("branch: %s %v", got, err)
		}
	}
	if app.rootEngineVersion != "" {
		t.Fatal("MCP leaked engine override")
	}
}
