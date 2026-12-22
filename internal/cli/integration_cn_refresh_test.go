package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIExistingCNCredentialRefresh(t *testing.T) {
	for _, kind := range []string{"nextjs", "go"} {
		for _, tc := range []struct {
			name, recorded, flag, env string
			reject                    bool
		}{
			{name: "unrecorded"}, {name: "recorded2", recorded: "2"}, {name: "explicit2", flag: "2"},
			{name: "flag3", flag: "3", reject: true}, {name: "env3", env: "3", reject: true}, {name: "recorded3", recorded: "3", reject: true},
		} {
			t.Run(kind+"/"+tc.name, func(t *testing.T) {
				home, root := t.TempDir(), t.TempDir()
				api := newFakeCLIBFF()
				defer api.server.Close()
				project := buildFakeProject("Existing CN", "prj_cn", "app_cn", "cn")
				api.projects[project.ProjectID] = &project
				persistSessionForIntegration(t, home)
				env := map[string]string{"AGORA_HOME": "", "XDG_CONFIG_HOME": home, "AGORA_API_BASE_URL": api.baseURL, "DO_NOT_TRACK": "1", "AGORA_ENGINE_VERSION": tc.env}
				if err := saveContext(env, projectContext{CurrentRegion: regionCN}); err != nil {
					t.Fatal(err)
				}
				target := filepath.Join(root, "existing")
				paths := map[string]string{"routing.txt": "CN endpoint and provider unchanged", "sdk-version.txt": "existing SDK revision"}
				example, envPath := "env.local.example", ".env.local"
				content := "NEXT_PUBLIC_AGORA_APP_ID=old\nNEXT_AGORA_APP_CERTIFICATE=old\nAGORA_AREA=CN\nCUSTOM_PROVIDER=keep\n"
				if kind == "go" {
					example, envPath = "server/.env.example", "server/.env"
					content = "AGORA_APP_ID=old\nAGORA_APP_CERTIFICATE=old\nAGORA_AREA=CN\nCUSTOM_PROVIDER=keep\n"
					paths["server/go.mod"] = "module example.com/existing\n\ngo 1.21\n"
				} else {
					paths["app/page.tsx"] = "// existing app\n"
				}
				paths[example] = content
				paths[envPath] = content
				for p, body := range paths {
					full := filepath.Join(target, p)
					if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(full, []byte(body), 0600); err != nil {
						t.Fatal(err)
					}
				}
				if tc.recorded != "" {
					if err := writeEngineSelection(target, engineSelection{EngineVersion: tc.recorded, Ref: "existing-ref", Region: regionCN}); err != nil {
						t.Fatal(err)
					}
				}
				metadataBefore, _ := os.ReadFile(filepath.Join(target, engineSelectionPath))
				args := []string{"quickstart", "env", "write", target, "--template", kind, "--project", "prj_cn", "--json"}
				if tc.flag != "" {
					args = append(args, "--engine-version", tc.flag)
				}
				res := runCLI(t, args, cliRunOptions{env: env, workdir: root})
				if tc.reject {
					if res.exitCode != 1 || !strings.Contains(res.stdout, "ENGINE_VERSION_") {
						t.Fatalf("expected version rejection: %+v", res)
					}
				} else if res.exitCode != 0 {
					t.Fatalf("credential refresh failed: %+v", res)
				}
				for p, before := range paths {
					after, err := os.ReadFile(filepath.Join(target, p))
					if err != nil {
						t.Fatal(err)
					}
					if p != envPath || tc.reject {
						if string(after) != before {
							t.Fatalf("changed %s", p)
						}
					} else {
						if !strings.Contains(string(after), "app_cn") || !strings.Contains(string(after), "AGORA_AREA=CN") || !strings.Contains(string(after), "CUSTOM_PROVIDER=keep") || strings.Contains(string(after), "CERTIFICATE=old") {
							t.Fatalf("credentials or custom fields incorrect: %s", after)
						}
					}
				}
				metadataAfter, err := os.ReadFile(filepath.Join(target, engineSelectionPath))
				if tc.recorded == "" {
					if !os.IsNotExist(err) {
						t.Fatalf("created engine metadata: %s %v", metadataAfter, err)
					}
				} else if err != nil || string(metadataBefore) != string(metadataAfter) {
					t.Fatal("rewrote engine metadata")
				}
			})
		}
	}
}
