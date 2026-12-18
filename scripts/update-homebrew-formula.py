"""Update the version and archive digests in the Agora CLI Homebrew formula."""

import argparse
import re
from pathlib import Path


def update(tag, manifest, formula):
    if not re.fullmatch(r"v(?:0|[1-9]\d*)(?:\.(?:0|[1-9]\d*)){2}", tag):
        raise ValueError(f"expected a stable release tag, got {tag!r}")

    source = formula.read_text()
    version = tag[1:]
    versions = re.findall(r'^  version "(\d+\.\d+\.\d+)"$', source, re.M)
    if len(versions) != 1:
        raise ValueError("expected one stable version in the formula")
    current = versions[0]
    if tuple(map(int, version.split("."))) < tuple(map(int, current.split("."))):
        raise ValueError(f"refusing to downgrade {current} to {version}")
    source = source.replace(f'  version "{current}"', f'  version "{version}"')
    checksums = manifest.read_text()
    for os_name in ("darwin", "linux"):
        for arch in ("amd64", "arm64"):
            platform = f"{os_name}_{arch}"
            archive = f"agora-cli_{tag}_{platform}.tar.gz"
            matches = re.findall(rf"^([0-9a-f]{{64}})[ \t]+{re.escape(archive)}$", checksums, re.M)
            if len(matches) != 1:
                raise ValueError(f"expected one SHA-256 for {archive}")
            source, count = re.subn(
                rf'("{platform}" => ")[0-9a-f]{{64}}"', rf'\g<1>{matches[0]}"', source
            )
            if count != 1:
                raise ValueError(f"expected one formula entry for {platform}")

    formula.write_text(source)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("tag")
    parser.add_argument("checksums", type=Path)
    parser.add_argument("--formula", type=Path, default=Path("Formula/agora-cli.rb"))
    args = parser.parse_args()
    try:
        update(args.tag, args.checksums, args.formula)
    except ValueError as error:
        parser.exit(1, f"{error}\n")
