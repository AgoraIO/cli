package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"golang.org/x/mod/semver"
)

// Resolve the global prefix from this executable and its matching npm command
// link. Local dependencies and npx caches have their links in node_modules/.bin.
func npmGlobalPrefix(exePath string) string {
	pkg := filepath.Dir(exePath)
	modules := filepath.Dir(pkg)
	if filepath.Base(pkg) != "agoraio-cli" || filepath.Base(modules) != "node_modules" {
		return ""
	}
	parent := filepath.Dir(modules)
	if runtime.GOOS == "windows" {
		if !strings.EqualFold(filepath.Base(exePath), "agora.exe") {
			return ""
		}
		shim, err := os.ReadFile(filepath.Join(parent, "agora.cmd"))
		if err == nil && strings.Contains(strings.ToLower(string(shim)), `\node_modules\agoraio-cli\launcher.cmd`) {
			return parent
		}
		return ""
	}
	if filepath.Base(parent) != "lib" {
		return ""
	}
	prefix := filepath.Dir(parent)
	target, err := filepath.EvalSymlinks(filepath.Join(prefix, "bin", "agora"))
	if err != nil || !sameCleanPath(target, exePath) {
		return ""
	}
	return prefix
}

func runNpm(ctx context.Context, prefix string, args ...string) ([]byte, error) {
	args = append([]string{"--prefix", prefix, "--global"}, args...)
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		// Run npm's JS entry point directly so a custom prefix never passes
		// through cmd.exe argument expansion.
		shim, err := exec.LookPath("npm.cmd")
		if err != nil {
			return nil, err
		}
		entry := filepath.Join(filepath.Dir(shim), "node_modules", "npm", "bin", "npm-cli.js")
		cmd = exec.CommandContext(ctx, "node", append([]string{"--", entry}, args...)...)
	} else {
		cmd = exec.CommandContext(ctx, "npm", args...)
	}
	cmd.Dir = prefix
	cmd.Stderr = os.Stderr
	return cmd.Output()
}

// npm 11 returns a string for a single version. npm 12 may wrap it in an array.
func parseNpmVersion(out []byte) (string, bool) {
	var version string
	if err := json.Unmarshal(out, &version); err != nil {
		var versions []string
		if err := json.Unmarshal(out, &versions); err != nil || len(versions) != 1 {
			return "", false
		}
		version = versions[0]
	}
	return version, semver.IsValid("v" + version)
}

func updateNpm(prefix, exePath, current string, check bool, result map[string]any) (map[string]any, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	out, err := runNpm(ctx, prefix, "view", "agoraio-cli@latest", "version", "--json", "--prefer-online")
	if err != nil {
		return nil, &cliError{Message: fmt.Sprintf("could not query the npm registry for agoraio-cli: %v", err), Code: "UPGRADE_NETWORK_FAILED"}
	}
	latest, valid := parseNpmVersion(out)
	if !valid {
		return nil, &cliError{Message: "npm returned an invalid latest version for agoraio-cli", Code: "UPGRADE_NETWORK_FAILED"}
	}
	result["latestVersion"] = latest
	if semver.Compare("v"+strings.TrimPrefix(current, "v"), "v"+latest) >= 0 {
		result["status"] = "up-to-date"
		return result, nil
	}
	if check {
		result["status"] = "dry-run"
		return result, nil
	}
	out, err = runNpm(ctx, prefix, "config", "get", "ignore-scripts")
	if err != nil || strings.TrimSpace(string(out)) != "false" {
		return nil, &cliError{Message: "npm must allow the agoraio-cli postinstall script to upgrade this installation", Code: "UPGRADE_INSTALL_FAILED"}
	}
	// Pin the version we checked even if latest moves during the install.
	_, err = runNpm(ctx, prefix, "install", "--allow-scripts=agoraio-cli", "agoraio-cli@"+latest)
	if err != nil {
		return nil, &cliError{Message: fmt.Sprintf("npm could not upgrade agoraio-cli in %s: %v", prefix, err), Code: "UPGRADE_INSTALL_FAILED"}
	}
	// npm can exit successfully with a skipped lifecycle script. Confirm the
	// command users will run is the native binary for the requested release.
	out, err = exec.CommandContext(ctx, exePath, "version", "--json").Output()
	var installed struct {
		OK   bool `json:"ok"`
		Data struct {
			Version string `json:"version"`
		} `json:"data"`
	}
	if err != nil || json.Unmarshal(out, &installed) != nil || !installed.OK || installed.Data.Version != latest {
		return nil, &cliError{Message: fmt.Sprintf("npm finished but the installed CLI at %s did not report version %s", exePath, latest), Code: "UPGRADE_INSTALL_FAILED"}
	}
	result["status"] = "upgraded"
	return result, nil
}
