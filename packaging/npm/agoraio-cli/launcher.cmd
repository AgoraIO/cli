:; echo 'Agora CLI setup is incomplete. Allow the agoraio-cli install script and reinstall.' >&2; exit 1
@echo off
if exist "%~dp0agora.exe" goto run
echo Agora CLI setup is incomplete. Allow the agoraio-cli install script and reinstall. 1>&2
exit /b 1
:run
"%~dp0agora.exe" %*
exit /b %errorlevel%
