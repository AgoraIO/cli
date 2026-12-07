'use strict';

const { execFileSync } = require('node:child_process');
const { createHash } = require('node:crypto');
const fs = require('node:fs');
const path = require('node:path');
const { version } = require('./package.json');

function downloadFrom(base, archive, temp) {
  for (const name of ['checksums.txt', archive]) {
    const url = base.replace(/\/$/, '') + '/v' + version + '/' + name;
    execFileSync(process.platform === 'win32' ? 'curl.exe' : 'curl', [
      '--disable', '--fail', '--location', '--silent', '--show-error',
      '--connect-timeout', '10', '--max-time', '120',
      '--output', path.join(temp, name), '--', url,
    ], { stdio: ['ignore', 'ignore', 'inherit'] });
  }
}

function install() {
  const os = { darwin: 'darwin', linux: 'linux', win32: 'windows' }[process.platform];
  const arch = { arm64: 'arm64', x64: 'amd64' }[process.arch];
  if (!os || !arch) throw new Error(`Unsupported platform: ${process.platform}/${process.arch}`);

  const windows = os === 'windows';
  const archive = `agora-cli_v${version}_${os}_${arch}.${windows ? 'zip' : 'tar.gz'}`;
  const github = process.env.RELEASES_DOWNLOAD_BASE_URL || 'https://github.com/AgoraIO/cli/releases/download';
  const mirror = process.env.S3_DOWNLOAD_BASE_URL || 'https://dl.agora.io/cli/releases';
  const mode = process.env.AGORA_INSTALL_SOURCE || 'auto';
  if (!['auto', 'github', 's3'].includes(mode)) {
    throw new Error('AGORA_INSTALL_SOURCE must be auto, github or s3.');
  }

  const temp = fs.mkdtempSync(path.join(__dirname, '.native-'));
  try {
    if (mode === 'auto') {
      try {
        downloadFrom(github, archive, temp);
      } catch (error) {
        if (error.code === 'ENOENT') throw error;
        console.error('agoraio-cli: GitHub download failed. Trying the Agora mirror.');
        downloadFrom(mirror, archive, temp);
      }
    } else {
      downloadFrom(mode === 'github' ? github : mirror, archive, temp);
    }

    const checksums = fs.readFileSync(path.join(temp, 'checksums.txt'), 'utf8');
    const matches = checksums.split(/\r?\n/).map(line => /^([a-f0-9]{64})\s+\*?(\S+)$/.exec(line))
      .filter(entry => entry && entry[2] === archive);
    const archivePath = path.join(temp, archive);
    const hash = createHash('sha256').update(fs.readFileSync(archivePath)).digest('hex');
    if (matches.length !== 1 || hash !== matches[0][1]) {
      throw new Error(`SHA-256 verification failed for ${archive}.`);
    }

    const binary = windows ? 'agora.exe' : 'agora';
    const staged = path.join(temp, binary);
    const fd = fs.openSync(staged, 'wx', 0o755);
    try {
      execFileSync(windows ? 'tar.exe' : 'tar', ['-xOf', archivePath, binary],
        { stdio: ['ignore', fd, 'inherit'] });
    } finally {
      fs.closeSync(fd);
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
