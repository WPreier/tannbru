$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot
$ver = "dev"
$verFile = Join-Path (Split-Path $PSScriptRoot -Parent) "VERSION"
if (Test-Path $verFile) {
  $ver = (Get-Content $verFile -Raw).Trim()
}
go mod tidy
go build -ldflags "-X main.Version=$ver" -o tannbru-contact.exe .
Write-Host "built ./tannbru-contact.exe ($ver)"
