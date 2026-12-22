package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func appendPlatformQuickstarts(templates []quickstartTemplate) []quickstartTemplate {
	for _, base := range templates {
		if !base.DefaultScenario || base.Template == "android" {
			continue
		}
		platform := base
		platform.ID = base.Template + "-platform"
		platform.Scenario = "platform"
		platform.DefaultScenario = false
		platform.AppDir = "platform"
		platform.RequiredFeatures = []string{}
		platform.Title = "Conversational AI Platform " + base.Template + " Quickstart"
		platform.Description = "Manage V3 agents, sessions, secrets, numbers and campaigns from the nested Platform app."
		layout := quickstartEnvLayout{EnvExamplePath: "env.example", EnvTargetPath: ".env", AppIDKey: "AGORA_APP_ID"}
		switch base.Template {
		case "go":
			layout.DetectPaths = []string{"env.example", "go.mod", "Makefile"}
			platform.InstallCommand = "make install"
		case "python":
			layout.DetectPaths = []string{"env.example", "server/pyproject.toml", "package.json"}
			platform.InstallCommand = "bun run install"
		case "nextjs":
			layout.DetectPaths = []string{"env.example", "src/app", "package.json"}
			layout.EnvTargetPath = ".env.local"
			platform.InstallCommand = "pnpm install --frozen-lockfile"
		}
		platform.EnvLayouts = []quickstartEnvLayout{layout}
		platform.EnvDocsSummary = "Writes only platform/ server environment: AGORA_APP_ID and available REST customer credentials. No App Certificate is required."
		platform.AdditionalSteps = []string{"# Set AGORA_CUSTOMER_ID and AGORA_CUSTOMER_SECRET in the Platform env file if they are not already configured; never use public frontend variables."}
		templates = append(templates, platform)
	}
	return templates
}

func platformLayoutError() error {
	return &cliError{Code: "QUICKSTART_PLATFORM_LAYOUT", Message: "The selected checkout does not contain a valid platform/ app for this template. Retry with --scenario platform --ref main, or verify the upstream ref. RTC files were not used."}
}

// Resolve once at the boundary, accepting checkout root or the app itself.
// Reject symlinked app/marker/env paths so credentials cannot leave the checkout.
func quickstartAppRoot(root string, template quickstartTemplate) (string, error) {
	if template.AppDir == "" {
		return root, nil
	}
	appRoot := filepath.Join(root, template.AppDir)
	if filepath.Base(root) == template.AppDir {
		appRoot = root
	}
	info, err := os.Lstat(appRoot)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", platformLayoutError()
	}
	layout, ok := template.defaultEnvLayout()
	if !ok {
		return "", platformLayoutError()
	}
	for _, path := range append(append([]string{}, layout.DetectPaths...), layout.EnvTargetPath) {
		if err := platformSafePath(appRoot, path); err != nil {
			return "", err
		}
	}
	if !matchesQuickstartEnvLayout(appRoot, layout) {
		return "", platformLayoutError()
	}
	data, err := os.ReadFile(filepath.Join(appRoot, layout.EnvExamplePath))
	if err != nil {
		return "", platformLayoutError()
	}
	for _, key := range []string{"AGORA_APP_ID", "AGORA_CUSTOMER_ID", "AGORA_CUSTOMER_SECRET"} {
		if _, ok := lookupDotenvValue(string(data), key); !ok {
			return "", platformLayoutError()
		}
	}
	return appRoot, nil
}

func platformSafePath(root, path string) error {
	if filepath.IsAbs(path) || path == ".." || strings.HasPrefix(filepath.Clean(path), ".."+string(filepath.Separator)) {
		return platformLayoutError()
	}
	current := root
	for _, part := range strings.Split(filepath.FromSlash(path), string(filepath.Separator)) {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			return platformLayoutError()
		}
	}
	return nil
}

func resolvePlatformTemplate(root, templateID string) (quickstartTemplate, error) {
	if templateID != "" {
		template, err := selectQuickstartDefinition(templateID, "platform")
		if err != nil {
			return quickstartTemplate{}, err
		}
		_, err = quickstartAppRoot(root, template)
		return template, err
	}
	for _, template := range quickstartTemplates() {
		if template.Scenario == "platform" {
			if _, err := quickstartAppRoot(root, template); err == nil {
				return template, nil
			}
		}
	}
	return quickstartTemplate{}, platformLayoutError()
}

func seedPlatformEnv(root string, template quickstartTemplate, layout quickstartEnvLayout, project projectDetail, environments ...map[string]string) (string, string, error) {
	appRoot, err := quickstartAppRoot(root, template)
	if err != nil {
		return "", "", err
	}
	path := filepath.Join(appRoot, layout.EnvTargetPath)
	data, err := os.ReadFile(path)
	status := "updated"
	if errors.Is(err, os.ErrNotExist) {
		data, err = os.ReadFile(filepath.Join(appRoot, layout.EnvExamplePath))
		status = "created"
	}
	if err != nil {
		return "", "", err
	}
	values := map[string]any{"AGORA_APP_ID": project.AppID}
	if len(environments) > 0 {
		for _, key := range []string{"AGORA_CUSTOMER_ID", "AGORA_CUSTOMER_SECRET"} {
			if existing, _ := lookupDotenvValue(string(data), key); existing != "" {
				continue
			}
			if value := environments[0][key]; value != "" {
				if !safeEnvText(value) {
					return "", "", fmt.Errorf("%s contains unsupported control characters; set it in the server environment", key)
				}
				values[key] = value
			}
		}
	}
	merged, _ := mergeEnvAssignments(string(data), values, nil, nil)
	file, err := os.CreateTemp(appRoot, ".agora-env-*")
	if err != nil {
		return "", "", err
	}
	defer os.Remove(file.Name())
	if _, err := file.WriteString(merged); err != nil {
		_ = file.Close()
		return "", "", err
	}
	if err := file.Close(); err != nil {
		return "", "", err
	}
	if err := os.Rename(file.Name(), path); err != nil {
		return "", "", err
	}

	return filepath.ToSlash(filepath.Join(template.AppDir, layout.EnvTargetPath)), status, nil
}

func platformCredentialsReady(root string, template quickstartTemplate) bool {
	appRoot, err := quickstartAppRoot(root, template)
	if err != nil {
		return false
	}
	layout, _ := template.defaultEnvLayout()
	data, err := os.ReadFile(filepath.Join(appRoot, layout.EnvTargetPath))
	if err != nil {
		return false
	}
	for _, key := range []string{"AGORA_CUSTOMER_ID", "AGORA_CUSTOMER_SECRET"} {
		value, _ := lookupDotenvValue(string(data), key)
		if value == "" {
			return false
		}
	}
	return true
}

func platformShellPath(path string) string {
	if runtime.GOOS == "windows" {
		return "'" + strings.ReplaceAll(path, "'", "''") + "'"
	}
	return "'" + strings.ReplaceAll(path, "'", "'\"'\"'") + "'"
}
