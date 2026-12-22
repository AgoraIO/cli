package cli

import (
	"os"
	"strings"
)

const regionalProviderGuidance = "# Some regions need your own LLM and TTS keys. Add LLM_API_KEY and TTS_API_KEY to the app env file before starting; never commit those secrets."

// Set the application's area from the selected Console region without touching
// provider credentials. Preserve global examples' US/EU/AP choices.
func syncQuickstartRegion(path, region string) error {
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
