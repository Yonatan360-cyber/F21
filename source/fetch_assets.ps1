# Fetches third-party tools that get embedded into F21Pro_Studio.exe, verifying SHA-256.
# Run from the source folder (Windows PowerShell 5+ or pwsh). Needs internet, npm and tar.
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
New-Item -ItemType Directory -Force -Path assets, bundle | Out-Null

function Test-Hash($path, $sha) { (Get-FileHash $path -Algorithm SHA256).Hash.ToLower() -eq $sha }

function Get-Verified($urls, $out, $sha) {
  foreach ($u in $urls) {
    try {
      Write-Host "Downloading $u"
      Invoke-WebRequest -Uri $u -OutFile $out -UseBasicParsing
      if (Test-Hash $out $sha) { Write-Host "OK $out"; return }
      Write-Host "Hash mismatch for $u"
    } catch { Write-Host "Failed $u : $_" }
  }
  throw "Could not fetch a verified copy of $out"
}

# 7-Zip standalone console build, taken from npm package 7zip-bin 5.2.0
$sevenSha = 'b0cfdeaf429f5cc53f85123dd8f5a5feb92c19d31aa34df257edf9a26be05f95'
if (-not ((Test-Path assets/7za.exe) -and (Test-Hash assets/7za.exe $sevenSha))) {
  $tmp = Join-Path ([System.IO.Path]::GetTempPath()) ('7zb' + [guid]::NewGuid().ToString('N'))
  New-Item -ItemType Directory -Path $tmp | Out-Null
  Push-Location $tmp
  npm pack 7zip-bin@5.2.0 --silent | Out-Null
  $tgz = (Get-ChildItem *.tgz | Select-Object -First 1).Name
  tar -xzf $tgz package/win/x64/7za.exe
  Pop-Location
  Copy-Item (Join-Path $tmp 'package/win/x64/7za.exe') assets/7za.exe -Force
  if (-not (Test-Hash assets/7za.exe $sevenSha)) { throw '7za.exe hash mismatch' }
}

Get-Verified @(
  'https://github.com/Noochtech/awesome-qin-f21-pro/releases/download/tools/SP_Flash_Tool_V5.zip',
  'https://hub.jtechforums.org/dl/78088615876be88c304f27460935a6edacc1eb8c50ce98f0c1c28387778a3e2c'
) 'bundle/SP_Flash_Tool_V5.zip' '78088615876be88c304f27460935a6edacc1eb8c50ce98f0c1c28387778a3e2c'

try {
  Get-Verified @(
    'https://hub.jtechforums.org/dl/160a760fd7b6ede492384663dda63cca5cac43ba85a998b2ef4a5ab5cf42709f',
    'https://drive.usercontent.google.com/download?id=1gHcu29Q_Gt2d996XylbsZM1Ix5LPeekh&export=download&confirm=t',
    'https://drive.google.com/uc?export=download&id=1gHcu29Q_Gt2d996XylbsZM1Ix5LPeekh'
  ) 'bundle/driver_auto_installer_exe_v5.1632.00.zip' '160a760fd7b6ede492384663dda63cca5cac43ba85a998b2ef4a5ab5cf42709f'
} catch {
  Write-Host 'WARNING: MediaTek driver not embedded; the app will offer to download it.'
  Remove-Item -Force -ErrorAction SilentlyContinue bundle/driver_auto_installer_exe_v5.1632.00.zip
}
Write-Host 'All assets ready.'
