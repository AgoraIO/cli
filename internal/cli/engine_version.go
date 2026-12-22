package cli

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Engine selection belongs to a local application, not an Agora project.
const engineSelectionPath = ".agora/engine.json"

type engineSelection struct {
	EngineVersion string `json:"engineVersion"`
	Ref           string `json:"ref"`
	Region        string `json:"region"`
}

func engineVersionValid(v string) bool { return v == "2" || v == "3" }

func (a *App) explicitEngineVersion() (string, error) {
	v := strings.TrimSpace(a.rootEngineVersion)
	if v == "" {
		v = strings.TrimSpace(a.env["AGORA_ENGINE_VERSION"])
	}
	if v != "" && !engineVersionValid(v) {
		return "", &cliError{Code: "ENGINE_VERSION_INVALID", Message: "Engine version must be 2 or 3. Use --engine-version 2 for the maintained V2 quickstart or --engine-version 3 for V3."}
	}
	return v, nil
}

func (a *App) engineRegion() (string, error) {
	ctx, err := loadContext(a.env)
	if err != nil {
		return "", err
	}
	return currentRegionFromContext(ctx), nil
}

func (a *App) selectEngine(template quickstartTemplate, ref, region string) (engineSelection, error) {
	explicit, err := a.explicitEngineVersion()
	if err != nil {
		return engineSelection{}, err
	}
	if template.Scenario != "voice-agent" && template.Scenario != "platform" {
		if explicit != "" {
			return engineSelection{}, &cliError{Code: "ENGINE_VERSION_UNSUPPORTED", Message: "--engine-version applies only to Conversational AI quickstarts. Omit it for this scenario."}
		}
		return engineSelection{Ref: ref, Region: region}, nil
	}
	// Keep old quickstart instructions working after the release branch merge.
	if ref == "v3" {
		ref = "main"
	}
	version := explicit
	// An explicit maintained branch is also a version choice. Preserve --ref for workshops.
	refVersion := ""
	if ref == "v2" {
		refVersion = "2"
	}
	if ref == "main" {
		refVersion = "3"
	}
	if version != "" && refVersion != "" && version != refVersion {
		return engineSelection{}, &cliError{Code: "ENGINE_VERSION_CONFLICT", Message: "The selected engine version conflicts with --ref. Use --engine-version 2 with --ref v2, or --engine-version 3 with --ref main."}
	}
	if version == "" {
		version = refVersion
	}
	if region == regionCN {
		if template.Scenario == "platform" {
			return engineSelection{}, platformRegionError()
		}
		if version == "3" {
			return engineSelection{}, engineCNError()
		}
		// Regional defaults take precedence over a saved global preference.
		if version == "" {
			version = "2"
		}
	}
	if version == "" && template.Scenario != "platform" && engineVersionValid(a.cfg.EngineVersion) {
		version = a.cfg.EngineVersion
	}
	if version == "" {
		version = "3"
	}
	if template.Scenario == "platform" && version != "3" {
		return engineSelection{}, &cliError{Code: "ENGINE_VERSION_UNSUPPORTED", Message: "The Platform scenario requires V3. Use --engine-version 3 for a global Platform quickstart, or --scenario voice-agent --engine-version 2 for V2."}
	}
	if ref == "" {
		if version == "2" {
			ref = "v2"
		} else {
			ref = "main"
		}
	}
	return engineSelection{EngineVersion: version, Ref: ref, Region: region}, nil
}

// Populate only after an approved public setup URL is available.
const engineCNHelpURL = ""

func engineCNError() error { return engineCNErrorWithHelp(engineCNHelpURL) }

func engineCNErrorWithHelp(helpURL string) error {
	message := "v3 is available only for global Console projects. Use --engine-version 2 for this project."
	if helpURL != "" {
		message += " Supported setup guidance: " + helpURL
	}
	return &cliError{Code: "ENGINE_VERSION_UNSUPPORTED", Message: message}
}

func platformRegionError() error {
	return &cliError{Code: "ENGINE_VERSION_UNSUPPORTED", Message: "Platform and direct API commands require a global Console project."}
}

func readEngineSelection(root string) (engineSelection, bool, error) {
	var selection engineSelection
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(engineSelectionPath)))
	if errors.Is(err, os.ErrNotExist) {
		return selection, false, nil
	}
	if err != nil {
		return selection, false, err
	}
	if json.Unmarshal(data, &selection) != nil || !engineVersionValid(selection.EngineVersion) || (selection.Region != regionGlobal && selection.Region != regionCN) {
		return selection, true, &cliError{Code: "ENGINE_VERSION_INVALID", Message: "Invalid .agora/engine.json. Restore the workspace's recorded engine version and region; changing metadata does not migrate the application."}
	}
	return selection, true, nil
}

func writeEngineSelection(root string, selection engineSelection) error {
	if selection.EngineVersion == "" {
		return nil
	}
	if err := platformSafePath(root, engineSelectionPath); err != nil {
		return err
	}
	return writeSecureJSON(filepath.Join(root, filepath.FromSlash(engineSelectionPath)), selection)
}

func engineGuidance(selection engineSelection, template string) map[string]any {
	message := "v3 is the default for new supported global apps; v2 remains maintained on the v2 branch. Use --engine-version 2 for one new app; changing the default never migrates existing apps."
	if selection.Region == regionCN {
		message = "v2 is the default for voice-agent quickstarts in the selected Console region. v3 and Platform are unavailable in this region. Existing apps are not migrated."
	}
	return map[string]any{
		"engineVersion": selection.EngineVersion, "ref": selection.Ref, "region": selection.Region,
		"scope":          "local quickstart; does not change the remote project or migrate an existing app",
		"v2Command":      "agora init my-v2-agent --template " + template + " --engine-version 2",
		"defaultCommand": "agora config update --engine-version 2",
		"message":        message,
	}
}

// Existing app env writes never adopt the new-app default or rewrite a version.
func (a *App) checkExistingEngine(root string, template quickstartTemplate, region string) (engineSelection, error) {
	explicit, err := a.explicitEngineVersion()
	if err != nil {
		return engineSelection{}, err
	}
	selection, found, err := readEngineSelection(root)
	if err != nil {
		return selection, err
	}
	// Credential refresh for an existing voice app does not scaffold or migrate it.
	// Legacy workspaces without metadata stay unclassified; never infer or save v2.
	if region == regionCN {
		if template.Scenario == "platform" {
			return selection, platformRegionError()
		}
		if template.Scenario == "voice-agent" && (explicit == "3" || (found && selection.EngineVersion == "3")) {
			return selection, engineCNError()
		}
	}
	if found && explicit != "" && explicit != selection.EngineVersion {
		return selection, &cliError{Code: "ENGINE_VERSION_CONFLICT", Message: "This app has a different recorded engine version. Omit the override to preserve it, or scaffold a separate app with --engine-version. Env write does not migrate code or dependencies."}
	}
	if found && template.Scenario == "platform" && selection.EngineVersion != "3" {
		return selection, &cliError{Code: "ENGINE_VERSION_CONFLICT", Message: "This V2 workspace cannot be configured as a V3 Platform app. Create a new global app with --scenario platform --engine-version 3."}
	}
	return selection, nil
}

func (a *App) requireV3Engine(options convoAIOptions) error {
	explicit, err := a.explicitEngineVersion()
	if err != nil {
		return err
	}
	region, err := a.engineRegion()
	if err != nil {
		return err
	}
	if region == regionCN {
		return platformRegionError()
	}
	version := explicit
	// Explicit resource selection avoids inheriting another app's engine choice.
	if options.Project == "" && options.AppID == "" {
		dir, err := os.Getwd()
		if err != nil {
			return err
		}
		for {
			selected, found, err := readEngineSelection(dir)
			if err != nil {
				return err
			}
			if found {
				if version == "" {
					version = selected.EngineVersion
				}
				region = selected.Region
				break
			}
			if binding, err := loadLocalProjectBinding(dir); err == nil {
				if binding.Region != "" {
					region = normalizeContextRegion(binding.Region)
				}
				break
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	if region == regionCN {
		return platformRegionError()
	}
	if version == "2" {
		return &cliError{Code: "ENGINE_VERSION_UNSUPPORTED", Message: "Direct convoai API commands are V3-only. V2 supports existing onboarding and quickstart workflows. To explicitly manage a global V3 resource, pass --engine-version 3 and its --app-id or --project; this does not upgrade an existing app."}
	}
	return nil
}

func promptEngineVersion(in io.Reader, out io.Writer) (string, error) {
	if _, err := fmt.Fprint(out, "Conversational AI version: [3] v3 (recommended), 2 v2 (maintained; still receives fixes). Press Enter for v3: "); err != nil {
		return "", err
	}
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	version := strings.TrimSpace(line)
	if version == "" {
		version = "3"
	}
	if !engineVersionValid(version) {
		return "", &cliError{Code: "ENGINE_VERSION_INVALID", Message: "Choose 2 or 3, or press Enter for V3. For automation pass --engine-version 2 or --engine-version 3."}
	}
	return version, nil
}

func (a *App) rememberEngineVersion(version string) error {
	next := a.cfg
	next.EngineVersion = version
	path, err := resolveConfigFilePath(a.env)
	if err != nil {
		return err
	}
	if err := writeSecureJSON(path, next); err != nil {
		return err
	}
	a.cfg = next
	return nil
}
