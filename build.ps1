param([string]$OutputPath = 'dist/ServerInstaller.exe')
$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
New-Item -ItemType Directory -Force .build,dist | Out-Null
$env:GOPATH = "$PSScriptRoot\.build\gopath"
$env:GOCACHE = "$PSScriptRoot\.build\gocache"
$env:GOTMPDIR = "$PSScriptRoot\.build"
$env:TEMP = "$PSScriptRoot\.build"
$env:TMP = $env:TEMP
$env:CGO_ENABLED = '1'
if (Test-Path "$PSScriptRoot\.build\toolchain\mingw64\bin\gcc.exe") { $env:PATH = "$PSScriptRoot\.build\toolchain\mingw64\bin;$env:PATH" }
go mod tidy
if ($LASTEXITCODE) { exit $LASTEXITCODE }
windres -i assets/icon.rc -o icon_windows_amd64.syso
if ($LASTEXITCODE) { exit $LASTEXITCODE }
go test -timeout 10m ./...
if ($LASTEXITCODE) { exit $LASTEXITCODE }
go test -timeout 2m fyne.io/fyne/v2/internal/painter -run TestFontCache -count=1
if ($LASTEXITCODE) { exit $LASTEXITCODE }
go build -ldflags '-H=windowsgui -s -w' -o $OutputPath .
if ($LASTEXITCODE) { exit $LASTEXITCODE }
Copy-Item -LiteralPath README.md -Destination dist\README.md
Copy-Item -LiteralPath docs\CYBERPUNK_THEME.md -Destination dist\CYBERPUNK_THEME.md
Copy-Item -LiteralPath docs\THEME_FRAMEWORK.md -Destination dist\THEME_FRAMEWORK.md
New-Item -ItemType Directory -Force dist\docs\illustrations | Out-Null
Copy-Item -LiteralPath docs\THEME_FRAMEWORK.md -Destination dist\docs\THEME_FRAMEWORK.md
Get-ChildItem -LiteralPath docs\illustrations -File | Copy-Item -Destination dist\docs\illustrations
Copy-Item -LiteralPath assets\example.sh -Destination dist\example.sh
New-Item -ItemType Directory -Force dist\assets | Out-Null
Copy-Item -LiteralPath assets\example.sh -Destination dist\assets\example.sh
New-Item -ItemType Directory -Force dist\licenses | Out-Null
Copy-Item -LiteralPath assets\material-symbols\LICENSE -Destination dist\licenses\Material-Symbols-LICENSE.txt
Copy-Item -LiteralPath assets\themes\cyberpunk\JetBrainsMono-OFL.txt -Destination dist\licenses\JetBrainsMono-OFL.txt
Copy-Item -LiteralPath assets\themes\cyberpunk\Rajdhani-OFL.txt -Destination dist\licenses\Rajdhani-OFL.txt
Copy-Item -LiteralPath third_party\fyne\LICENSE -Destination dist\licenses\Fyne-LICENSE.txt
New-Item -ItemType Directory -Force dist\licenses\fyne-fonts | Out-Null
Get-ChildItem -LiteralPath third_party\fyne\theme\font -Filter 'LICENSE*.txt' | Copy-Item -Destination dist\licenses\fyne-fonts
New-Item -ItemType Directory -Force dist\fonts | Out-Null
if (Test-Path assets\fonts) { Copy-Item assets\fonts\* dist\fonts -Force }
$artifactHash = (Get-FileHash -LiteralPath $OutputPath -Algorithm SHA256).Hash.ToLowerInvariant()
$artifactName = Split-Path -Leaf $OutputPath
Set-Content -LiteralPath "${OutputPath}.sha256" -Value "$artifactHash  $artifactName" -Encoding ASCII
exit 0
