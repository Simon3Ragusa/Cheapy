# Starts the app in development mode ON THE FAKE DATA, never on the real one.
# It works on a COPY of devdata/ in %TEMP%, made again at every start: trials do not dirty devdata
# (which the tests need). With -Empty it starts from an empty folder, to try the first setup.
# Preview also in the browser: http://localhost:34115
param([switch]$Empty)
$env:Path = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User') + ";$env:USERPROFILE\go\bin"
$copy = Join-Path $env:TEMP 'Cheapy-dev'
if (Test-Path $copy) { Remove-Item $copy -Recurse -Force }
New-Item -ItemType Directory $copy | Out-Null
if (-not $Empty) { Copy-Item "$PSScriptRoot\..\devdata\*" $copy -Recurse }
$env:CHEAPY_HOME = $copy
Write-Host "Fake data in $copy"
Set-Location $PSScriptRoot
wails dev -browser=false
