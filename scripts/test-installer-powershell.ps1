$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

$installerPath = (Resolve-Path (Join-Path $PSScriptRoot '..\install.ps1')).Path
$env:AGORA_TEST_INSTALLER_PATH = $installerPath

# This harness is intentionally executed in a child pwsh process. The installer
# is evaluated with the same pipeline shape as `irm ... | iex`, then the harness
# prints a marker that proves the caller PowerShell session stayed alive.
$inlineHarness = @'
$ErrorActionPreference = 'Stop'
$env:AGORA_INSTALL_SOURCE = 'invalid'
$installerText = Get-Content -LiteralPath $env:AGORA_TEST_INSTALLER_PATH -Raw
$expectedFailureObserved = $false
try {
    $installerText | Invoke-Expression
    throw 'Installer returned normally for invalid AGORA_INSTALL_SOURCE.'
} catch {
    $exitCode = $_.Exception.Data['AgoraInstallerExitCode']
    if ($exitCode -ne 2) {
        throw
    }
    $expectedFailureObserved = $true
}
if (-not $expectedFailureObserved) {
    throw 'Expected the inline installer failure to be observed by the caller.'
}
Write-Output 'CALLER_ALIVE'
'@

$inlineHarnessPath = Join-Path ([System.IO.Path]::GetTempPath()) ("agora-installer-inline-" + [System.Guid]::NewGuid().ToString('N') + '.ps1')
Set-Content -LiteralPath $inlineHarnessPath -Value $inlineHarness -Encoding UTF8
$successHarness = @'
$ErrorActionPreference = 'Stop'
$installerText = Get-Content -LiteralPath $env:AGORA_TEST_INSTALLER_PATH -Raw
$uninstallDir = Join-Path ([System.IO.Path]::GetTempPath()) ("agora-installer-success-" + [System.Guid]::NewGuid().ToString('N'))
try {
    New-Item -ItemType Directory -Force -Path $uninstallDir | Out-Null
    Set-Content -LiteralPath (Join-Path $uninstallDir 'agora.exe') -Value 'fixture'
    Set-Content -LiteralPath (Join-Path $uninstallDir 'agora.install.json') -Value '{}'
    $env:AGORA_TEST_UNINSTALL_DIR = $uninstallDir
    $successInstallerText = $installerText.Replace(
        '# ---- Main ------------------------------------------------------------------',
        "`$Uninstall = `$true`n`$InstallDir = `$env:AGORA_TEST_UNINSTALL_DIR`n# ---- Main ------------------------------------------------------------------"
    )
    $successInstallerText | Invoke-Expression
    if (Test-Path -LiteralPath (Join-Path $uninstallDir 'agora.exe')) {
        throw 'Inline uninstall did not remove agora.exe.'
    }
    if (Test-Path -LiteralPath (Join-Path $uninstallDir 'agora.install.json')) {
        throw 'Inline uninstall did not remove the install receipt.'
    }
    Write-Output 'SUCCESS_CALLER_ALIVE'
} finally {
    Remove-Item Env:AGORA_TEST_UNINSTALL_DIR -ErrorAction SilentlyContinue
    if (Test-Path -LiteralPath $uninstallDir) {
        Remove-Item -LiteralPath $uninstallDir -Recurse -Force -ErrorAction SilentlyContinue
    }
}
'@
$successHarnessPath = Join-Path ([System.IO.Path]::GetTempPath()) ("agora-installer-success-" + [System.Guid]::NewGuid().ToString('N') + '.ps1')
Set-Content -LiteralPath $successHarnessPath -Value $successHarness -Encoding UTF8
$unexpectedHarness = @'
$ErrorActionPreference = 'Stop'
$installerText = Get-Content -LiteralPath $env:AGORA_TEST_INSTALLER_PATH -Raw
$injectedText = $installerText.Replace(
    'Set-StrictMode -Version Latest',
    "throw 'UNEXPECTED_INLINE_FAILURE'`nSet-StrictMode -Version Latest"
)
try {
    $injectedText | Invoke-Expression
    throw 'Injected unexpected inline exception was swallowed.'
} catch {
    if ($_.Exception.Message -notmatch 'UNEXPECTED_INLINE_FAILURE') {
        throw
    }
}
Write-Output 'UNEXPECTED_EXCEPTION_PROPAGATED'
'@
$unexpectedHarnessPath = Join-Path ([System.IO.Path]::GetTempPath()) ("agora-installer-unexpected-" + [System.Guid]::NewGuid().ToString('N') + '.ps1')
Set-Content -LiteralPath $unexpectedHarnessPath -Value $unexpectedHarness -Encoding UTF8

$previousNativePreference = $PSNativeCommandUseErrorActionPreference
$PSNativeCommandUseErrorActionPreference = $false
try {
    $inlineOutput = & pwsh -NoProfile -File $inlineHarnessPath 2>&1 | Out-String
    $inlineExitCode = $LASTEXITCODE
    if ($inlineExitCode -ne 0) {
        throw "Inline installer invocation exited the caller process with code $inlineExitCode. Output: $inlineOutput"
    }
    if ($inlineOutput -notmatch 'CALLER_ALIVE') {
        throw "Inline installer invocation did not return to its caller. Output: $inlineOutput"
    }

    $successOutput = & pwsh -NoProfile -File $successHarnessPath 2>&1 | Out-String
    $successExitCode = $LASTEXITCODE
    if ($successExitCode -ne 0) {
        throw "Successful inline installer invocation exited the caller process with code $successExitCode. Output: $successOutput"
    }
    if ($successOutput -notmatch 'SUCCESS_CALLER_ALIVE') {
        throw "Successful inline installer invocation did not return to its caller. Output: $successOutput"
    }

    $unexpectedOutput = & pwsh -NoProfile -File $unexpectedHarnessPath 2>&1 | Out-String
    $unexpectedExitCode = $LASTEXITCODE
    if ($unexpectedExitCode -ne 0) {
        throw "Unexpected inline exception was not propagated correctly. Output: $unexpectedOutput"
    }
    if ($unexpectedOutput -notmatch 'UNEXPECTED_EXCEPTION_PROPAGATED') {
        throw "Unexpected inline exception regression check did not run. Output: $unexpectedOutput"
    }

    # File execution must retain the documented non-zero exit code contract.
    $env:AGORA_INSTALL_SOURCE = 'invalid'
    $fileOutput = & pwsh -NoProfile -ExecutionPolicy Bypass -File $installerPath 2>&1 | Out-String
    $fileExitCode = $LASTEXITCODE
    if ($fileExitCode -ne 2) {
        throw "File installer invocation returned $fileExitCode instead of usage code 2. Output: $fileOutput"
    }

    Write-Output 'PowerShell installer inline and process-mode regression checks passed.'
} finally {
    $PSNativeCommandUseErrorActionPreference = $previousNativePreference
    Remove-Item Env:AGORA_TEST_INSTALLER_PATH, Env:AGORA_INSTALL_SOURCE -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath $inlineHarnessPath -Force -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath $successHarnessPath -Force -ErrorAction SilentlyContinue
    Remove-Item -LiteralPath $unexpectedHarnessPath -Force -ErrorAction SilentlyContinue
}
