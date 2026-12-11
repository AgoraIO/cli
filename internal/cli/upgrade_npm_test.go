package cli

import "testing"

func TestParseNpmVersion(t *testing.T) {
	for _, input := range []string{`"1.2.3-rc.1"`, `["1.2.3-rc.1"]`} {
		if got, ok := parseNpmVersion([]byte(input)); !ok || got != "1.2.3-rc.1" {
			t.Errorf("parseNpmVersion(%s) = %q, %t", input, got, ok)
		}
	}
	for _, input := range []string{`[]`, `["1.2.3","1.2.4"]`, `"latest"`, `["invalid"]`, `null`, `[null]`, `[123]`, `{}`, `["1.2.3"`} {
		if got, ok := parseNpmVersion([]byte(input)); ok {
			t.Errorf("parseNpmVersion(%s) accepted %q", input, got)
		}
	}
}
