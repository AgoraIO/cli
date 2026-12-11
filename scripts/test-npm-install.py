"""Exercise npm's native command links in an isolated registry, prefix and cache."""

import functools
import http.server
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import threading

ROOT = Path(__file__).resolve().parents[1]
PACKAGES = ROOT / "packaging/npm"
WINDOWS = os.name == "nt"


class Registry(http.server.SimpleHTTPRequestHandler):
    def log_message(self, *args):
        pass


def exercise(directory, registry):
    prefix = directory / "npm prefix"
    commands = prefix if WINDOWS else prefix / "bin"
    env = dict(os.environ, npm_config_registry=registry, npm_config_audit="false",
               npm_config_cache=str(directory / "cache"), npm_config_fund="false",
               AGORA_HOME=str(directory / "config"), AGORA_TELEMETRY_DISABLED="1")
    npm = shutil.which("npm.cmd" if WINDOWS else "npm")

    def run(*args, cwd=directory, environment=env):
        return subprocess.check_output(args, cwd=cwd, env=environment, text=True).strip()

    target = run("node", "-p", "process.platform + '-' + process.arch")
    platform_package = "agoraio-cli-" + target
    binary = "agora.exe" if WINDOWS else "agora"
    native_env = dict(env, PATH=str(commands))
    if WINDOWS:
        native_env["PATH"] += os.pathsep + str(Path(os.environ["SystemRoot"]) / "System32")

    def invoke(alias, *args, environment=native_env):
        if WINDOWS:
            return run(os.environ["ComSpec"], "/d", "/c", alias, *args, environment=environment)
        return run(commands / alias, *args, environment=environment)

    packages = {}
    for version in ("0.0.0-test.1", "0.0.0-test.2"):
        for name in (platform_package, "agoraio-cli"):
            stage = directory / version / name
            shutil.copytree(PACKAGES / name, stage)
            manifest_path = stage / "package.json"
            manifest = json.loads(manifest_path.read_text())
            manifest["version"] = version
            if name == platform_package:
                (stage / "bin").mkdir(exist_ok=True)
                run("go", "build", "-ldflags", "-X github.com/AgoraIO/cli/internal/cli.version=" + version,
                    "-o", stage / "bin" / binary, ".", cwd=ROOT)
                expected = {"package.json", "bin/" + binary}
            else:
                manifest["optionalDependencies"] = dict.fromkeys(manifest["optionalDependencies"], version)
                expected = {"package.json", "install.cjs", "launcher.cmd"}
            manifest_path.write_text(json.dumps(manifest))
            packed = json.loads(run(npm, "pack", "--json", "--pack-destination", directory, cwd=stage))
            assert len(packed) == 1, packed
            pack = packed[0] if isinstance(packed, list) else packed[name]
            assert (pack["name"], pack["version"]) == (name, version), pack
            assert {item["path"] for item in pack["files"]} == expected
            manifest["dist"] = dict(tarball=registry + "/" + pack["filename"], integrity=pack["integrity"])
            metadata = packages.setdefault(name, {"name": name, "versions": {}})
            metadata["versions"][version] = manifest
            metadata["dist-tags"] = {"latest": version}
            (directory / name).write_text(json.dumps(metadata))

        if version == "0.0.0-test.1":
            run(npm, "install", "-g", "--prefix", prefix, "--allow-scripts=agoraio-cli", "agoraio-cli@" + version)
        else:
            # A different active npm prefix must never redirect this update.
            upgrade_env = dict(env, npm_config_prefix=str(directory / "other prefix"), AGORA_ALLOW_UPGRADE_IN_CI="1")
            pending = json.loads(invoke("agora", "update", "--check", "--json", environment=upgrade_env))["data"]
            assert pending["status"] == "dry-run" and pending["latestVersion"] == version, pending
            assert json.loads(invoke("agora", "version", "--json"))["data"]["version"] == "0.0.0-test.1"
            blocked = json.loads(invoke("agora", "update", "--json",
                                        environment=dict(upgrade_env, CI="true", AGORA_ALLOW_UPGRADE_IN_CI="0")))["data"]
            assert blocked["ciBlocked"] and blocked["status"] == "manual"
            failure = subprocess.run([os.environ["ComSpec"], "/d", "/c", "agora", "update", "--json"]
                                     if WINDOWS else [commands / "agora", "update", "--json"],
                                     env=dict(upgrade_env, PATH=str(commands) + os.pathsep + env["PATH"],
                                              npm_config_ignore_scripts="true"),
                                     cwd=directory, capture_output=True, text=True)
            assert failure.returncode and json.loads(failure.stdout)["error"]["code"] == "UPGRADE_INSTALL_FAILED"
            assert json.loads(invoke("agora", "version", "--json"))["data"]["version"] == "0.0.0-test.1"
            updated = json.loads(invoke("agora", "update", "--json", environment=upgrade_env))["data"]
            assert updated["status"] == "upgraded" and updated["latestVersion"] == version, updated
            assert not (directory / "other prefix" / "node_modules").exists()
            assert not (directory / "other prefix" / "lib" / "node_modules").exists()
        for alias in ("agora", "agoraio-cli"):
            assert json.loads(invoke(alias, "version", "--json"))["data"]["version"] == version
        if WINDOWS:
            ps = shutil.which("pwsh") or shutil.which("powershell")
            result = run(ps, "-NoProfile", "-Command", "agora.ps1 version --json", environment=native_env)
            assert json.loads(result)["data"]["version"] == version
        checked = json.loads(invoke("agora", "upgrade", "--check", "--json", environment=env))["data"]
        assert checked["installMethod"] == "npm" and checked["status"] == "up-to-date", checked
    run(npm, "uninstall", "-g", "--prefix", prefix, "agoraio-cli")
    for alias in ("agora", "agoraio-cli"):
        for suffix in ("", ".cmd", ".ps1"):
            assert not os.path.lexists(commands / (alias + suffix))
    subprocess.run(["go", "test", "-tags=npm_e2e", "-count=1", "-run", "^TestPackagedNPXRecipe$", "./internal/cli"],
                   cwd=ROOT, check=True, env=dict(env, npm_config_prefix=str(prefix),
                                                  NPM_TEST_PYTHON=sys.executable, NPM_TEST_VERSION=version))
    result = run(npm, "exec", "--yes", "--allow-scripts=agoraio-cli", "--package=agoraio-cli@" + version,
                 "--", "agora", "version", "--json", environment=dict(env, npm_config_cache=str(directory / "npx")))
    assert json.loads(result)["data"]["version"] == version
    local = run(npm, "exec", "--yes", "--allow-scripts=agoraio-cli", "--package=agoraio-cli@" + version,
                "--", "agora", "update", "--json", environment=dict(env, npm_config_cache=str(directory / "npx")))
    assert json.loads(local)["data"]["status"] == "manual"
    # Missing and mismatched binaries must fail before replacing the launcher.
    launcher = stage / "launcher.cmd"
    original = launcher.read_bytes()
    for reason in ("Missing ", "Expected "):
        failed = subprocess.run(["node", "install.cjs"], cwd=stage, env=env, capture_output=True, text=True)
        assert failed.returncode and reason in failed.stderr, failed.stderr
        assert launcher.read_bytes() == original and not list(stage.glob(".native-*"))
        if reason == "Missing ":
            wrong_package = stage / "node_modules" / platform_package
            wrong_package.mkdir(parents=True)
            (wrong_package / "package.json").write_text(json.dumps({"name": platform_package, "version": "0.0.1"}))
    print(f"npm install, upgrade, native aliases, uninstall, npx recipe init and npm exec passed on {target}")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory(prefix="agora-npm-") as temporary:
        directory = Path(temporary)
        handler = functools.partial(Registry, directory=temporary)
        with http.server.ThreadingHTTPServer(("127.0.0.1", 0), handler) as server:
            threading.Thread(target=server.serve_forever, daemon=True).start()
            try:
                exercise(directory, "http://127.0.0.1:" + str(server.server_port))
            finally:
                server.shutdown()
