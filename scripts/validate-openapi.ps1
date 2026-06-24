$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location $Root

if (-not (Get-Command npx -ErrorAction SilentlyContinue)) {
  Write-Error "npx is required (Node.js 18+)."
}

Write-Host "Linting api/openapi.yaml..."
npx --yes @redocly/cli@1 lint --config api/redocly.yaml api/openapi.yaml
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "Linting api/user-svc-internal.yaml..."
npx --yes @redocly/cli@1 lint --config api/redocly.yaml api/user-svc-internal.yaml
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host "OpenAPI specs are valid."
