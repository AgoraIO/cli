'use strict';

const fs = require('node:fs');
const path = require('node:path');
const manifest = require('./package.json');

function install() {
  const platform = `agoraio-cli-${process.platform}-${process.arch}`;
  if (!Object.hasOwn(manifest.optionalDependencies, platform)) {
    throw new Error(`Unsupported platform: ${process.platform}/${process.arch}`);
  }

  let platformManifest;
  try {
    platformManifest = require.resolve(`${platform}/package.json`);
  } catch (error) {
    if (error.code !== 'MODULE_NOT_FOUND') throw error;
    throw new Error(`Missing ${platform}@${manifest.version}. Reinstall agoraio-cli with --include=optional.`);
  }
  const { name, version } = require(platformManifest);
  if (name !== platform || version !== manifest.version) {
    throw new Error(`Expected ${platform}@${manifest.version}, found ${name}@${version}. Reinstall agoraio-cli.`);
  }

  const windows = process.platform === 'win32';
  const binary = windows ? 'agora.exe' : 'agora';
  const source = path.join(path.dirname(platformManifest), 'bin', binary);
  const temp = fs.mkdtempSync(path.join(__dirname, '.native-'));
  try {
    const staged = path.join(temp, binary);
    try {
      fs.linkSync(source, staged);
    } catch (error) {
      if (!['EXDEV', 'EPERM', 'EACCES', 'ENOTSUP', 'EMLINK'].includes(error.code)) throw error;
      fs.copyFileSync(source, staged);
    }
    fs.chmodSync(staged, 0o755);
    fs.renameSync(staged, path.join(__dirname, windows ? binary : 'launcher.cmd'));
  } finally {
    fs.rmSync(temp, { recursive: true, force: true });
  }
}

try {
  install();
} catch (error) {
  console.error(`agoraio-cli: ${error.message}`);
  process.exitCode = 1;
}
