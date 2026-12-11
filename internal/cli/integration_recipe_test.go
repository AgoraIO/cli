package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func newToolCallingRecipeCatalog(t *testing.T) string {
	t.Helper()
	recipeRepo := createLocalGitRepo(t, map[string]string{
		"README.md":           "# Tool Calling\n",
		"server/.env.example": "AGORA_APP_ID=\nAGORA_APP_CERTIFICATE=\nCUSTOM_LLM_URL=\n",
	})
	recipes := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/recipes/tool-calling" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"schemaVersion": 1,
			"recipe": map[string]any{
				"slug":          "tool-calling",
				"title":         "Tool Calling",
				"mainRepoUrl":   recipeRepo,
				"recipeUrl":     "https://recipes.agora.io/recipes/tool-calling",
				"recipeRawUrl":  "https://example.com/RECIPE.md",
				"primaryPrompt": "Follow the official recipe.",
				"type":          "ai",
				"official":      true,
				"cli": map[string]any{
					"projectType": "python",
					"env": map[string]any{
						"examplePath":       "server/.env.example",
						"targetPath":        "server/.env.local",
						"appIdKey":          "AGORA_APP_ID",
						"appCertificateKey": "AGORA_APP_CERTIFICATE",
					},
					"installCommand": "bun run setup",
					"runCommand":     "bun run dev",
				},
			},
		})
	}))
	t.Cleanup(recipes.Close)
	return recipes.URL + "/api/v1"
}

func TestCLIInitFromOfficialRecipeUsesCatalogEnvContract(t *testing.T) {
	for _, transport := range []string{"cli", "mcp"} {
		for _, tc := range []struct {
			name                   string
			features, wantFeatures []string
			reuse                  bool
		}{
			{name: "defaults", wantFeatures: []string{"rtc", "rtm", "convoai"}},
			{name: "rtc", features: []string{"rtc"}, wantFeatures: []string{"rtc"}},
			{name: "convoai", features: []string{"convoai"}, wantFeatures: []string{"rtm", "convoai"}},
			{name: "reuse", reuse: true, wantFeatures: []string{}},
			{name: "reuse with features", reuse: true, features: []string{"convoai"}, wantFeatures: []string{}},
		} {
			t.Run(transport+"/"+tc.name, func(t *testing.T) {

				configHome := t.TempDir()
				rootDir := t.TempDir()
				api := newFakeCLIBFF()
				defer api.server.Close()
				persistSessionForIntegration(t, configHome)
				if tc.reuse {
					project := buildFakeProject("Existing RTC", "prj_0001", "app_0001", "global")
					api.projects[project.ProjectID] = &project
				}

				recipesURL := newToolCallingRecipeCatalog(t)

				targetDir := filepath.Join(rootDir, "tool-demo")
				commonEnv := map[string]string{"AGORA_HOME": "", "XDG_CONFIG_HOME": configHome, "AGORA_API_BASE_URL": api.baseURL, "AGORA_RECIPES_BASE_URL": recipesURL, "AGORA_LOG_LEVEL": "error"}
				collector, readEvents := analyticsRecorder(t)
				commonEnv["AGORA_TELEMETRY_URL"] = collector.URL
				commonEnv["DO_NOT_TRACK"] = ""
				commonEnv["AGORA_TELEMETRY_ENABLED"] = "1"
				commonEnv["AGORA_SENTRY_ENABLED"] = "1"
				enable := runCLI(t, []string{"telemetry", "enable", "--json"}, cliRunOptions{env: commonEnv})
				if enable.exitCode != 0 {
					t.Fatalf("consent failed: %+v", enable)
				}
				var result cliResult
				if transport == "cli" {
					args := []string{"init", "tool-demo", "--recipe", "tool-calling", "--dir", targetDir, "--json"}
					if tc.reuse {
						args = append(args, "--project", "prj_0001")
					} else {
						args = append(args, "--new-project")
					}
					for _, feature := range tc.features {
						args = append(args, "--feature", feature)
					}
					result = runCLI(t, args, cliRunOptions{env: commonEnv, workdir: rootDir})
				} else {
					t.Chdir(rootDir)
					for key, value := range commonEnv {
						t.Setenv(key, value)
					}
					app, err := NewApp()
					if err != nil {
						t.Fatal(err)
					}
					args := map[string]any{"name": "tool-demo", "recipe": "tool-calling", "dir": targetDir, "newProject": !tc.reuse, "features": tc.features}
					if tc.reuse {
						args["project"] = "prj_0001"
					}
					data, err := app.callMCPTool("agora.init", args, nil)
					if err != nil {
						t.Fatal(err)
					}
					raw, err := json.Marshal(data)
					if err != nil {
						t.Fatal(err)
					}
					result = cliResult{stdout: string(raw)}
				}

				if result.exitCode != 0 || !strings.Contains(result.stdout, `"sourceType":"recipe"`) || !strings.Contains(result.stdout, `"sourceId":"tool-calling"`) || !strings.Contains(result.stdout, `"envPath":"server/.env.local"`) {
					t.Fatalf("unexpected recipe init result: %+v", result)
				}

				stageCounts := map[string]int{}
				events := waitAnalytics(t, readEvents, func(events []analyticsEvent) bool {
					for _, e := range events {
						if e.Event == "cli_init_completed" {
							return true
						}
					}
					return false
				})
				creations := 0
				for _, e := range events {
					if e.Event == "cli_project_create_completed" {
						creations++
					}
				}
				if (tc.reuse && creations != 0) || (!tc.reuse && creations != 1) {
					t.Fatalf("wrong creation count %d", creations)
				}
				for _, event := range events {
					if event.Event == "cli_init_stage_completed" {
						stage, _ := event.Properties["stage"].(string)
						stageCounts[stage]++
					}
				}
				if stageCounts["validate"] != 1 || stageCounts["source_resolve"] != 1 {
					t.Fatalf("recipe validation stages duplicated or missing: %+v", stageCounts)
				}

				wantFeatures, err := json.Marshal(tc.wantFeatures)
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(result.stdout, `"enabledFeatures":`+string(wantFeatures)) {
					t.Fatalf("unexpected enabled features: %s", result.stdout)
				}
				api.mu.Lock()
				project := api.projects["prj_0001"]
				rtm, convoai := project.FeatureState.RTMEnabled, project.FeatureState.ConvoAIEnabled
				writes := 0
				for _, request := range api.requests {
					if request.Method != http.MethodGet {
						writes++
					}
				}
				api.mu.Unlock()
				if rtm != slices.Contains(tc.wantFeatures, "rtm") || convoai != slices.Contains(tc.wantFeatures, "convoai") {
					t.Fatalf("unexpected API feature state: rtm=%v convoai=%v", rtm, convoai)
				}
				if tc.reuse && writes != 0 {
					t.Fatalf("recipe reuse made %d remote writes", writes)
				}
				if tc.name == "defaults" {
					doctor := runCLI(t, []string{"project", "doctor", "--deep", "--json"}, cliRunOptions{env: commonEnv, workdir: targetDir})
					var report struct {
						Data projectDoctorResult `json:"data"`
					}
					if err := json.Unmarshal([]byte(doctor.stdout), &report); err != nil {
						t.Fatal(err)
					}
					if doctor.exitCode != 2 || !report.Data.Healthy || report.Data.Status != "warning" || len(report.Data.BlockingIssues) != 0 {
						t.Fatalf("recipe incorrectly blocked: %+v", doctor)
					}
				}
				envFile, err := os.ReadFile(filepath.Join(targetDir, "server", ".env.local"))
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(string(envFile), "AGORA_APP_ID=app_0001") || !strings.Contains(string(envFile), "CUSTOM_LLM_URL=") {
					t.Fatalf("unexpected recipe env: %s", envFile)
				}
				binding, err := loadLocalProjectBinding(targetDir)
				if err != nil {
					t.Fatal(err)
				}
				if !analyticsIDPattern.MatchString(binding.OperationID) || binding.OperationID != events[0].OperationID {
					t.Fatalf("recipe binding does not match telemetry operation: %q", binding.OperationID)
				}
				if binding.Recipe != "tool-calling" || binding.Template != "" || binding.ProjectType != "python" || binding.EnvPath != "server/.env.local" {
					t.Fatalf("unexpected recipe binding: %+v", binding)
				}
				if _, err := os.Stat(filepath.Join(targetDir, ".git")); !os.IsNotExist(err) {
					t.Fatalf("expected cloned recipe git metadata removed, got %v", err)
				}

			})
		}
	}
}

func TestCLIRecipeResolutionFailsBeforeProjectCreation(t *testing.T) {
	api := newFakeCLIBFF()
	defer api.server.Close()
	recipes := httptest.NewServer(http.NotFoundHandler())
	defer recipes.Close()

	result := runCLI(t, []string{"init", "missing-demo", "--recipe", "missing", "--new-project", "--json"}, cliRunOptions{
		env: map[string]string{
			"AGORA_HOME":             t.TempDir(),
			"AGORA_API_BASE_URL":     api.baseURL,
			"AGORA_RECIPES_BASE_URL": recipes.URL,
			"AGORA_LOG_LEVEL":        "error",
		},
	})
	if result.exitCode != 1 || !strings.Contains(result.stdout, `"code":"RECIPE_NOT_FOUND"`) {
		t.Fatalf("expected RECIPE_NOT_FOUND, got %+v", result)
	}
	api.mu.Lock()
	defer api.mu.Unlock()
	if len(api.projects) != 0 {
		t.Fatalf("recipe resolution created a project: %+v", api.projects)
	}
}

func TestCLIInitRejectsRecipeAndTemplateTogether(t *testing.T) {
	result := runCLI(t, []string{"init", "demo", "--template", "python", "--recipe", "tool-calling", "--json"}, cliRunOptions{
		env: map[string]string{"AGORA_HOME": t.TempDir(), "AGORA_LOG_LEVEL": "error"},
	})
	if result.exitCode != 1 || !strings.Contains(result.stdout, `"code":"INIT_SOURCE_CONFLICT"`) {
		t.Fatalf("expected INIT_SOURCE_CONFLICT, got %+v", result)
	}
}
