# Builds the app and installs it for everyday use, in %LOCALAPPDATA%\Programs\Cheapy,
# with the shortcut on the Desktop. The data is not touched (it is in %APPDATA%\Cheapy).
# Useful to try a change before publishing a release.
#   .\install-local.ps1            app with window      -> shortcut "Cheapy"
#   .\install-local.ps1 -Browser   also the browser version -> shortcut "Cheapy (browser)"
#   .\install-local.ps1 -NoBuild   installs what is already built
# The two versions use the same data: one opens at a time (the second warns and does not start).
param([switch]$Browser, [switch]$NoBuild)
$ErrorActionPreference = 'Stop'
$env:Path = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User') + ";$env:USERPROFILE\go\bin"
Set-Location $PSScriptRoot

if (-not $NoBuild) {
    wails build -clean -trimpath -ldflags "-s -w"   # also builds the frontend
    if ($LASTEXITCODE -ne 0) { throw 'Build failed' }
    if ($Browser) {
        go build -tags web -trimpath -ldflags "-s -w" -o build\bin\Cheapy-server.exe .
        if ($LASTEXITCODE -ne 0) { throw 'Build of the browser version failed' }
    }
}

$dir = Join-Path $env:LOCALAPPDATA 'Programs\Cheapy'
New-Item -ItemType Directory -Force $dir | Out-Null
$desktop = [Environment]::GetFolderPath('Desktop')
$sh = New-Object -ComObject WScript.Shell

function Install-Program([string]$name, [string]$shortcut, [string]$description) {
    $source = Join-Path $PSScriptRoot "build\bin\$name"
    if (-not (Test-Path $source)) { throw "Missing ${source}: build first (without -NoBuild)" }
    $dest = Join-Path $dir $name
    try { Copy-Item $source $dest -Force }
    catch { throw "Cannot replace ${dest}: close Cheapy and try again." }
    $lnk = Join-Path $desktop $shortcut
    $c = $sh.CreateShortcut($lnk)
    $c.TargetPath = $dest
    $c.Arguments = ''
    $c.WorkingDirectory = $dir
    $c.IconLocation = "$(Join-Path $dir 'Cheapy.exe'),0"
    $c.Description = $description
    $c.Save()
    Write-Host "Installed: $dest  ->  $lnk"
}

Install-Program 'Cheapy.exe' 'Cheapy.lnk' 'Cheapy'
if ($Browser) {
    Install-Program 'Cheapy-server.exe' 'Cheapy (browser).lnk' 'Cheapy in the browser (keep the black window open)'
}
