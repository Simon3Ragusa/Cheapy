# Installs (or updates) FinanceTracker on Windows, downloading the latest version published on GitHub.
# Paste in PowerShell:
#   irm https://raw.githubusercontent.com/Simon3Ragusa/FinanceTracker/main/install.ps1 | iex
# The browser version is no longer published: -Browser only explains how to switch, it installs nothing.
# The data stays where it is (%APPDATA%\FinanceTracker): reinstalling does not touch it.
# Messages follow the language of the system (Italian or English).
param([switch]$Browser, [string]$Dir = (Join-Path $env:LOCALAPPDATA 'Programs\FinanceTracker'), [switch]$NoShortcuts)

& {
    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'   # without the progress bar the download is much faster
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
    $it = (Get-UICulture).TwoLetterISOLanguageName -eq 'it'
    function Msg([string]$italian, [string]$english) { if ($it) { $italian } else { $english } }

    # before any download: the old browser command must not install anything by surprise
    if ($Browser) {
        Write-Host ("`nX " + (Msg 'La versione browser non viene più pubblicata: non ho installato niente.' 'The browser version is no longer published: nothing was installed.')) -ForegroundColor Red
        Write-Host (Msg "Chiudi la versione browser (la finestra nera), poi installa l'app con:" 'Close the browser version (the black window), then install the app with:')
        Write-Host '  irm https://raw.githubusercontent.com/Simon3Ragusa/FinanceTracker/main/install.ps1 | iex' -ForegroundColor Cyan
        Write-Host (Msg "L'app usa la stessa cartella dei dati: niente viene spostato o cancellato." 'The app uses the same data folder: nothing is moved or deleted.')
        return
    }

    $base = 'https://github.com/Simon3Ragusa/FinanceTracker/releases/latest/download'
    $tmp = Join-Path ([IO.Path]::GetTempPath()) ("FinanceTracker-" + [Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Force $tmp | Out-Null

    function Get-ReleaseFile([string]$name) {
        $file = Join-Path $tmp $name
        try { Invoke-WebRequest -UseBasicParsing "$base/$name" -OutFile $file }
        catch { throw (Msg "Download di $name non riuscito: sei online? ($($_.Exception.Message))" "Download of $name failed: are you online? ($($_.Exception.Message))") }
        return $file
    }

    try {
        Write-Host ("`n> " + (Msg "Cerco l'ultima versione" 'Looking for the latest version')) -ForegroundColor Cyan
        $sums = @{}
        foreach ($line in Get-Content (Get-ReleaseFile 'SHA256SUMS')) {
            $p = $line -split '\s+', 2
            if ($p.Count -eq 2) { $sums[$p[1].TrimStart('*')] = $p[0].ToLower() }
        }

        New-Item -ItemType Directory -Force $Dir | Out-Null
        $desktop = [Environment]::GetFolderPath('Desktop')
        $start = Join-Path ([Environment]::GetFolderPath('Programs')) 'FinanceTracker'
        $sh = New-Object -ComObject WScript.Shell
        $icon = Join-Path $Dir 'FinanceTracker.exe'

        function Install-Program([string]$source, [string]$name, [string]$shortcut, [string]$description) {
            Write-Host ("> " + (Msg "Scarico $name" "Downloading $name")) -ForegroundColor Cyan
            $file = Get-ReleaseFile $source
            if ((Get-FileHash $file -Algorithm SHA256).Hash.ToLower() -ne $sums[$source]) {
                throw (Msg "Il file $source è arrivato danneggiato: riprova." "The file $source arrived damaged: try again.")
            }
            Unblock-File $file
            $dest = Join-Path $Dir $name
            # while it is open it cannot be overwritten, but it can be renamed: the old copy is deleted at the next start
            $old = Join-Path $Dir ".$name.old"
            Remove-Item $old -Force -ErrorAction SilentlyContinue
            if (Test-Path $dest) { Move-Item $dest $old -Force }
            Move-Item $file $dest -Force
            if (-not $NoShortcuts) {
                New-Item -ItemType Directory -Force $start | Out-Null
                foreach ($lnk in @((Join-Path $desktop $shortcut), (Join-Path $start $shortcut))) {
                    $c = $sh.CreateShortcut($lnk)
                    $c.TargetPath = $dest
                    $c.WorkingDirectory = $Dir
                    $c.IconLocation = "$icon,0"
                    $c.Description = $description
                    $c.Save()
                }
            }
            Write-Host ("  " + (Msg 'installato' 'installed') + ": $dest") -ForegroundColor Green
        }

        Install-Program 'FinanceTracker-windows.exe' 'FinanceTracker.exe' 'FinanceTracker.lnk' 'FinanceTracker'
        Write-Host ("`n" + (Msg 'Fatto: apri FinanceTracker dal collegamento sul Desktop o dal menu Start.' 'Done: open FinanceTracker from the shortcut on the Desktop or from the Start menu.')) -ForegroundColor Green
        Write-Host (Msg "D'ora in poi l'app si aggiorna da sola: quando esce una versione nuova te lo propone." 'From now on the app updates itself: when a new version comes out it offers it to you.')
    } catch {
        Write-Host "`nX $($_.Exception.Message)" -ForegroundColor Red
    } finally {
        Remove-Item $tmp -Recurse -Force -ErrorAction SilentlyContinue
    }
}
