# Copyright 2026 Ing. Wolfgang Preier
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

$ErrorActionPreference = "Continue"
Set-Location $PSScriptRoot
$version = "dev"
$verFile = Join-Path (Split-Path $PSScriptRoot -Parent) "VERSION"
if (Test-Path $verFile) { $version = (Get-Content $verFile -Raw).Trim() }

Write-Output "tannbru security report"
Write-Output "version: $version"
Write-Output "time: $([DateTime]::Now.ToString('yyyy-MM-ddTHH:mm:ssK'))"
Write-Output ""
Write-Output "## go"
go version
Write-Output ""
Write-Output "## modules"
go list -m all
Write-Output ""
Write-Output "## govulncheck"
$gov = Get-Command govulncheck -ErrorAction SilentlyContinue
if (-not $gov) {
  Write-Output "govulncheck fehlt. go install golang.org/x/vuln/cmd/govulncheck@latest"
} else {
  & govulncheck ./...
  Write-Output "govulncheck exit: $LASTEXITCODE"
}
Write-Output ""
Write-Output "## bewertung"
Write-Output "Migrationspfad und Algorithmusliste: docs/SECURITY.md"
