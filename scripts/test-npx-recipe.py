"""Check the packed npx entry point against the Go integration fixtures."""

import json
import os
from pathlib import Path
import shutil
import subprocess
import sys

from jsonschema import Draft202012Validator

ROOT = Path(__file__).resolve().parents[1]
ENVELOPE = Draft202012Validator(json.loads((ROOT / "docs/schema/envelope.v1.json").read_text()))


def exercise(version):
    npx = shutil.which("npx.cmd" if os.name == "nt" else "npx")
    cache = Path.cwd() / "npx-cache"
    env = dict(os.environ, npm_config_cache=str(cache))
    command = [npx, "--yes", "--allow-scripts=agoraio-cli", "agoraio-cli@" + version]

    def invoke(*args, exit_code=0, progress=False, environment=env):
        result = subprocess.run([*command, *args, "--json"], env=environment, capture_output=True, text=True)
        assert result.returncode == exit_code, (args, result.returncode, result.stdout, result.stderr)
        # Parse every line, including unexpected blank or diagnostic lines.
        records = [json.loads(line) for line in result.stdout.splitlines()]
        assert records, (args, result.stderr)
        events, terminal = records[:-1], records[-1]
        assert bool(events) == progress, records
        for event in events:
            assert "ok" not in event and event["event"] == "progress" and event["command"] == args[0], event
            for field in ("stage", "message", "timestamp"):
                assert isinstance(event[field], str) and event[field], event
        ENVELOPE.validate(terminal)
        assert terminal["command"] == args[0] and terminal["ok"] is (exit_code == 0), terminal
        assert terminal["meta"]["outputMode"] == "json" and terminal["meta"]["exitCode"] == result.returncode, terminal
        return terminal

    recipe_args = ["--recipe", "tool-calling", "--project", "prj_0001"]
    for name in ("fresh", "cached"):
        if name == "cached":
            env["npm_config_offline"] = "true"
        terminal = invoke("init", name, *recipe_args, progress=True)
        data = terminal["data"]
        assert data["sourceType"] == "recipe" and data["sourceId"] == data["recipe"] == "tool-calling", data
        assert data["projectId"] == "prj_0001" and data["status"] == "ready", data
        target = Path(name)
        assert Path(data["path"]).samefile(target)
        assert (target / "README.md").read_text() == "# Tool Calling\n"
        assert data["envPath"] == "server/.env.local"
        dotenv = (target / data["envPath"]).read_text().splitlines()
        assert "AGORA_APP_ID=app_0001" in dotenv and "CUSTOM_LLM_URL=" in dotenv, dotenv
        assert any(line.startswith("AGORA_APP_CERTIFICATE=") and line.split("=", 1)[1] for line in dotenv)
        assert data["metadataPath"] == ".agora/project.json"
        binding = json.loads((target / data["metadataPath"]).read_text())
        assert all(binding[key] == data[key] for key in ("recipe", "projectId", "envPath")), binding

    assert invoke("version")["data"]["version"] == version
    unauthenticated = invoke("init", "no-login", *recipe_args, exit_code=3,
                             environment=dict(env, AGORA_HOME=str(Path.cwd() / "empty-home")))
    assert unauthenticated["error"]["code"] == "AUTH_UNAUTHENTICATED", unauthenticated
    conflict = invoke("init", "invalid", *recipe_args, "--template", "python", exit_code=1)
    assert conflict["error"]["code"] == "INIT_SOURCE_CONFLICT", conflict
    # The catalog points to a local git repository. Deny file transport after project resolution.
    failed = invoke("init", "clone-failure", *recipe_args, exit_code=1, progress=True,
                    environment=dict(env, GIT_ALLOW_PROTOCOL="https"))
    assert "git clone failed" in failed["error"]["message"], failed


if __name__ == "__main__":
    exercise(sys.argv[1])
