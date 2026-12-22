package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIRegionalTemplateCapabilities(t *testing.T) {
	for _, kind := range []string{"go", "python", "nextjs", "android"} {
		for _, tc := range []struct {
			name      string
			area, tts bool
		}{
			{"neither", false, false}, {"area only", true, false}, {"tts only", false, true}, {"both", true, true},
		} {
			t.Run(kind+"/"+tc.name, func(t *testing.T) {
				home, root := t.TempDir(), t.TempDir()
				api := newFakeCLIBFF()
				defer api.server.Close()
				p := buildFakeProject("CN", "prj_cn", "app_cn", "cn")
				api.projects[p.ProjectID] = &p
				persistSessionForIntegration(t, home)
				env := map[string]string{"AGORA_HOME": "", "XDG_CONFIG_HOME": home, "AGORA_API_BASE_URL": api.baseURL, "DO_NOT_TRACK": "1", "AGORA_ENGINE_VERSION": ""}
				if err := saveContext(env, projectContext{CurrentRegion: regionCN}); err != nil {
					t.Fatal(err)
				}
				example, target := "server/.env.example", "server/.env"
				body := "AGORA_APP_ID=\nAGORA_APP_CERTIFICATE=\n"
				markers := map[string]string{}
				switch kind {
				case "go":
					markers["server/go.mod"] = "module example.com/app\n"
				case "python":
					markers["server/requirements.txt"] = "agora-agents>=2,<3\n"
				case "nextjs":
					example, target = "env.local.example", ".env.local"
					body = "NEXT_PUBLIC_AGORA_APP_ID=\nNEXT_AGORA_APP_CERTIFICATE=\n"
					markers["app/page.tsx"] = "//app"
				case "android":
					target = "server/.env.local"
					markers["server/requirements-dev.txt"] = "agora-agents>=2,<3\n"
					markers["app/src/main/AndroidManifest.xml"] = "<manifest/>"
				}
				if tc.area {
					body += "AGORA_AREA=US\n"
				}
				if tc.tts {
					body += "# Optional TTS_API_KEY for this template\n"
				}
				markers[example] = body
				markers[target] = "LLM_API_KEY=keep-llm\nTTS_API_KEY=keep-tts\nLLM_MODEL=keep-model\n"
				for path, content := range markers {
					full := filepath.Join(root, path)
					if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(full, []byte(content), 0600); err != nil {
						t.Fatal(err)
					}
				}
				res := runCLI(t, []string{"quickstart", "env", "write", root, "--template", kind, "--project", "prj_cn", "--json"}, cliRunOptions{env: env, workdir: root})
				if res.exitCode != 0 {
					t.Fatalf("%+v", res)
				}
				after, err := os.ReadFile(filepath.Join(root, target))
				if err != nil {
					t.Fatal(err)
				}
				area, present := lookupDotenvValue(string(after), "AGORA_AREA")
				if tc.area {
					if !present || area != "CN" {
						t.Fatalf("supported area absent: %s", after)
					}
				} else if present {
					t.Fatalf("invented unsupported area: %s", after)
				}
				for _, value := range []string{"LLM_API_KEY=keep-llm", "TTS_API_KEY=keep-tts", "LLM_MODEL=keep-model"} {
					if !strings.Contains(string(after), value) {
						t.Fatalf("changed provider config: %s", after)
					}
				}
				if strings.Contains(res.stdout, "TTS_API_KEY") != tc.tts {
					t.Fatalf("wrong provider guidance: %s", res.stdout)
				}
				if (!tc.area || !tc.tts) && !strings.Contains(strings.ToLower(res.stdout), "unsupported") && !strings.Contains(strings.ToLower(res.stdout), "not support") {
					t.Fatalf("unsupported template claimed ready: %s", res.stdout)
				}
			})
		}
	}
}

func TestRegionalCapabilityMissingExample(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	original := "AGORA_AREA=US\nTTS_API_KEY=preserve\n"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	if err := syncQuickstartRegion(path, regionCN, filepath.Join(t.TempDir(), "missing.example")); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil || string(after) != original {
		t.Fatalf("missing example changed config: %s %v", after, err)
	}
}

func TestCLICNCapabilityFollowsSelectedRef(t *testing.T) {
	repo := createLocalGitRepo(t, map[string]string{"env.local.example": "NEXT_PUBLIC_AGORA_APP_ID=\nNEXT_AGORA_APP_CERTIFICATE=\n", "app/page.tsx": "//app"})
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s %v", out, err)
		}
	}
	runGit("branch", "v2")
	runGit("checkout", "-b", "docs/v2-point-to-main")
	if err := os.WriteFile(filepath.Join(repo, "env.local.example"), []byte("NEXT_PUBLIC_AGORA_APP_ID=\nNEXT_AGORA_APP_CERTIFICATE=\nAGORA_AREA=US\nTTS_API_KEY=\n"), 0600); err != nil {
		t.Fatal(err)
	}
	runGit("-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-am", "regional capability")
	for _, operation := range []string{"init", "create"} {
		for _, ref := range []string{"", "docs/v2-point-to-main"} {
			t.Run(operation+"/"+ref, func(t *testing.T) {
				home, root := t.TempDir(), t.TempDir()
				api := newFakeCLIBFF()
				defer api.server.Close()
				p := buildFakeProject("CN", "prj_cn", "app_cn", "cn")
				api.projects[p.ProjectID] = &p
				persistSessionForIntegration(t, home)
				env := map[string]string{"AGORA_HOME": "", "XDG_CONFIG_HOME": home, "AGORA_API_BASE_URL": api.baseURL, "DO_NOT_TRACK": "1", "AGORA_ENGINE_VERSION": "", "AGORA_QUICKSTART_NEXTJS_REPO_URL": repo}
				if err := saveContext(env, projectContext{CurrentRegion: regionCN}); err != nil {
					t.Fatal(err)
				}
				target := filepath.Join(root, "demo")
				args := []string{"quickstart", "create", "demo", "--template", "nextjs", "--project", "prj_cn", "--dir", target, "--json"}
				if operation == "init" {
					args = append([]string{"init"}, args[2:]...)
				}
				if ref != "" {
					args = append(args, "--ref", ref)
				}
				res := runCLI(t, args, cliRunOptions{env: env, workdir: root})
				if res.exitCode != 0 {
					t.Fatalf("%+v", res)
				}
				body, err := os.ReadFile(filepath.Join(target, ".env.local"))
				if err != nil {
					t.Fatal(err)
				}
				area, present := lookupDotenvValue(string(body), "AGORA_AREA")
				if ref == "" && present {
					t.Fatalf("unsupported v2 gotarea: %s", body)
				}
				if ref != "" && (!present || area != "CN") {
					t.Fatalf("supported ref missing area: %s", body)
				}
				lines := strings.Split(strings.TrimSpace(res.stdout), "\n")
				var envelope struct {
					OK   bool `json:"ok"`
					Data struct {
						Status              string `json:"status"`
						EnvStatus           string `json:"envStatus"`
						EngineVersion       string `json:"engineVersion"`
						AreaSettingDeclared *bool  `json:"areaSettingDeclared"`
					} `json:"data"`
				}
				if err := json.Unmarshal([]byte(lines[len(lines)-1]), &envelope); err != nil {
					t.Fatal(err)
				}
				wantEnv := "region-unsupported"
				if ref != "" {
					wantEnv = "credentials-required"
				}
				if !envelope.OK || envelope.Data.Status != "setup-required" || envelope.Data.EnvStatus != wantEnv || envelope.Data.EngineVersion != "2" || envelope.Data.AreaSettingDeclared == nil || *envelope.Data.AreaSettingDeclared != (ref != "") {
					t.Fatalf("lost regional setup result: %s", res.stdout)
				}
				if ref == "" && !strings.Contains(res.stdout, "unsupported") {
					t.Fatalf("lost remediation: %s", res.stdout)
				}
				if strings.Contains(res.stdout, "TTS_API_KEY") != (ref != "") {
					t.Fatalf("guidance notfromselectedref: %s", res.stdout)
				}
			})
		}
	}
}
