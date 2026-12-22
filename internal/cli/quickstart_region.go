package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const regionalProviderGuidance = "# Some regions need your own LLM and TTS keys. Add LLM_API_KEY and TTS_API_KEY to the app env file before starting; never commit those secrets."

// Set the application's area from the selected Console region without touching
// provider credentials. Preserve global examples' US/EU/AP choices.
func syncQuickstartRegion(path, region string, examplePaths ...string) error {
	if region == regionCN {
		example := ""
		if len(examplePaths) > 0 {
			example = examplePaths[0]
		}
		capability, err := inspectRegionCapabilities(example)
		if err != nil {
			return err
		}
		if !capability.Area {
			return nil
		}
	}

	area := "CN"
	if region != regionCN {
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		regional := false
		for _, line := range strings.Split(string(data), "\n") {
			if dotenvLineKey(line) != "AGORA_AREA" {
				continue
			}
			_, value, _ := strings.Cut(line, "=")
			value, _, _ = strings.Cut(value, "#")
			value = strings.Trim(strings.TrimSpace(value), "\"'")
			if strings.EqualFold(value, "CN") || strings.EqualFold(value, "CHINA") {
				regional = true
			}
		}
		if !regional {
			return nil
		}
		area = "US"
	}
	_, err := writeEnvAssignmentsFile(path, "", map[string]any{"AGORA_AREA": area}, false, true, nil, nil)
	return err
}

type regionCapabilities struct {
	Area         bool
	ProviderKeys bool
}

func inspectRegionCapabilities(examplePath string) (regionCapabilities, error) {
	var capability regionCapabilities
	if examplePath == "" {
		return capability, nil
	}
	data, err := os.ReadFile(examplePath)
	if errors.Is(err, os.ErrNotExist) {
		return capability, nil
	}
	if err != nil {
		return capability, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		if dotenvLineKey(line) == "AGORA_AREA" {
			capability.Area = true
		}
	}
	capability.ProviderKeys = strings.Contains(string(data), "TTS_API_KEY")
	return capability, nil
}

func regionalSetupGuidance(capability regionCapabilities) []string {
	steps := []string{}
	if !capability.Area || !capability.ProviderKeys {
		steps = append(steps, "# This checkout does not declare all region-specific setup options in its env example. Regional setup is unsupported by this checkout; an area setting alone does not verify its providers. Use a checkout with documented regional support before starting.")
	}
	if capability.ProviderKeys {
		steps = append(steps, regionalProviderGuidance)
	}
	return steps
}

func applyRegionalSetupResult(result map[string]any, capability regionCapabilities) {
	result["areaSettingDeclared"] = capability.Area
	steps, _ := result["nextSteps"].([]string)
	result["nextSteps"] = append(regionalSetupGuidance(capability), steps...)
	if !capability.Area || !capability.ProviderKeys {
		result["status"] = "setup-required"
		result["envStatus"] = "region-unsupported"
	} else if capability.ProviderKeys {
		result["status"] = "setup-required"
		result["envStatus"] = "credentials-required"
	}
}

func regionExamplePath(root, path string) string {
	if path == "" {
		return ""
	}
	return filepath.Join(root, filepath.FromSlash(path))
}
