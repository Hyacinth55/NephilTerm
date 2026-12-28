@echo off
setlocal
cd /d "%~dp0"
where go >nul 2>nul || (echo Go 1.26+ is required for build. & exit /b 1)
for /f "delims=" %%G in ('go env GOPATH') do set "PATH=%%G\bin;%PATH%"
where wails >nul 2>nul || (echo Wails v2 CLI was not found. & exit /b 1)
set "GOOS=windows"
set "GOARCH=amd64"
if not exist "build\windows" mkdir "build\windows"
copy /Y "frontend\icons\app.png" "build\appicon.png" >nul || exit /b 1
go run "scripts\png2ico.go" "frontend\icons\app.png" "build\windows\icon.ico" || exit /b 1
wails build -m -platform windows/amd64 -skipbindings -skipembedcreate -s -trimpath -ldflags "-s -w" || exit /b 1
if not exist "dist" mkdir "dist"
move /Y "build\bin\NephilTerm.exe" "dist\NephilTerm.exe" >nul || exit /b 1
copy /Y "LICENSE" "dist\LICENSE" >nul || exit /b 1
copy /Y "THIRD_PARTY_NOTICES.txt" "dist\THIRD_PARTY_NOTICES.txt" >nul || exit /b 1
echo Built: %CD%\dist\NephilTerm.exe
if exist "%ProgramFiles(x86)%\Inno Setup 6\ISCC.exe" (
  "%ProgramFiles(x86)%\Inno Setup 6\ISCC.exe" "installer\nephilterm.iss" || exit /b 1
  echo Installer: %CD%\dist\NephilTerm_Setup_x64.exe
)
exit /b 0
