//go:build npm_e2e

package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// The packaging harness supplies a loopback registry containing the packed CLI.
// Keep the auth, project and recipe services identical to the native init tests.
func TestPackagedNPXRecipe(t *testing.T) {
	api := newFakeCLIBFF()
	defer api.server.Close()
	project := buildFakeProject("Existing RTC", "prj_0001", "app_0001", "global")
	api.projects[project.ProjectID] = &project

	configHome := t.TempDir()
	persistSessionForIntegration(t, configHome)
	t.Setenv("XDG_CONFIG_HOME", configHome)
	t.Setenv("AGORA_HOME", "")
	t.Setenv("AGORA_API_BASE_URL", api.baseURL)
	t.Setenv("AGORA_RECIPES_BASE_URL", newToolCallingRecipeCatalog(t))
	t.Setenv("DO_NOT_TRACK", "1")

	script, err := filepath.Abs("../../scripts/test-npx-recipe.py")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), os.Getenv("NPM_TEST_PYTHON"), script, os.Getenv("NPM_TEST_VERSION"))
	cmd.Dir = t.TempDir()
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
