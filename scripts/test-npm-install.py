"""Exercise npm's native command links in an isolated registry, prefix and cache."""

import functools
import hashlib
import http.server
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import threading
import tarfile
import zipfile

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
               AGORA_INSTALL_SOURCE="auto", RELEASES_DOWNLOAD_BASE_URL=registry + "/github",
               S3_DOWNLOAD_BASE_URL=registry + "/mirror", AGORA_HOME=str(directory / "config"), AGORA_TELEMETRY_DISABLED="1")
    npm = shutil.which("npm.cmd" if WINDOWS else "npm")

    def run(*args, cwd=directory, environment=env):
        return subprocess.check_output(args, cwd=cwd, env=environment, text=True).strip()

    target = run("node", "-p", "process.platform + '-' + process.arch")
    goos = run("go", "env", "GOOS")
    goarch = run("go", "env", "GOARCH")
    binary = "agora.exe" if WINDOWS else "agora"
    native_env = dict(env, PATH=str(commands))
    if WINDOWS:
        native_env["PATH"] += os.pathsep + str(Path(os.environ["SystemRoot"]) / "System32")

    def invoke(alias, *args, environment=native_env):
        if WINDOWS:
            return run(os.environ["ComSpec"], "/d", "/c", alias, *args, environment=environment)
        return run(commands / alias, *args, environment=environment)

    metadata = {"name": "agoraio-cli", "versions": {}}
    for version, source in (("0.0.0-test.1", "github"), ("0.0.0-test.2", "mirror")):
        stage = directory / version
        shutil.copytree(PACKAGES / "agoraio-cli", stage)
        manifest_path = stage / "package.json"
        manifest = json.loads(manifest_path.read_text())
        manifest["version"] = version
        manifest_path.write_text(json.dumps(manifest))
        pack = json.loads(run(npm, "pack", "--json", "--pack-destination", directory, cwd=stage))[0]
        assert {item["path"] for item in pack["files"]} == {"package.json", "install.cjs", "launcher.cmd"}
        manifest["dist"] = dict(tarball=registry + "/" + pack["filename"], integrity=pack["integrity"])
        metadata["versions"][version] = manifest
        metadata["dist-tags"] = {"latest": version}
        (directory / "agoraio-cli").write_text(json.dumps(metadata))

        release = directory / source / ("v" + version)
        release.mkdir(parents=True)
        run("go", "build", "-ldflags", "-X github.com/AgoraIO/cli/internal/cli.version=" + version,
            "-o", stage / binary, ".", cwd=ROOT)
        extension = "zip" if WINDOWS else "tar.gz"
        archive = release / f"agora-cli_v{version}_{goos}_{goarch}.{extension}"
        if WINDOWS:
            with zipfile.ZipFile(archive, "w") as bundle:
                bundle.write(stage / binary, binary)
        else:
            with tarfile.open(archive, "w:gz") as bundle:
                bundle.add(stage / binary, arcname=binary)
        digest = hashlib.sha256(archive.read_bytes()).hexdigest()
        (release / "checksums.txt").write_text(f"{digest}  {archive.name}\n")

        if source == "github":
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
    result = run(npm, "exec", "--yes", "--allow-scripts=agoraio-cli", "--package=agoraio-cli@" + version,
                 "--", "agora", "version", "--json", environment=dict(env, npm_config_cache=str(directory / "npx")))
    assert json.loads(result)["data"]["version"] == version
    local = run(npm, "exec", "--yes", "--allow-scripts=agoraio-cli", "--package=agoraio-cli@" + version,
                "--", "agora", "update", "--json", environment=dict(env, npm_config_cache=str(directory / "npx")))
    assert json.loads(local)["data"]["status"] == "manual"
    # A bad checksum must fail before replacing an existing installation.
    launcher = stage / "launcher.cmd"
    original = launcher.read_bytes()
    (release / "checksums.txt").write_text("0" * 64 + f"  {archive.name}\n")
    failed = subprocess.run(["node", "install.cjs"], cwd=stage, env=env, capture_output=True, text=True)
    assert failed.returncode and "SHA-256 verification failed" in failed.stderr
    assert launcher.read_bytes() == original and not list(stage.glob(".native-*"))
    print(f"npm install, upgrade, native aliases, uninstall and npm exec passed on {target}")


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
