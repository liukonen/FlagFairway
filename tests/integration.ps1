# Integration test for FlagFairway using Docker
# Builds the image, runs it detached, exercises the HTTP API, then cleans up.
# Usage:
#   pwsh -File tests\integration.ps1
# Environment variables:
#   IMAGE_NAME - docker image tag (default: flagfairway:integration-test)
#   HOST_PORT  - host port to map 8080 to (default: 18411)
#
# Example:
#   $env:HOST_PORT = "19090"
#   .\tests\integration.ps1

param(
    [string]$ImageName = $(if ($env:IMAGE_NAME) { $env:IMAGE_NAME } else { "flagfairway:integration-test" }),
    [string]$HostPort = $(if ($env:HOST_PORT) { $env:HOST_PORT } else { "18411" })
)

$ErrorActionPreference = "Stop"
$ContainerName = "flagfairway-integration-test"
$Base = "http://127.0.0.1:$HostPort"

function Invoke-Step {
    param([string]$Name, [scriptblock]$Block)
    Write-Host ""
    Write-Host "==> $Name"
    & $Block
}

function Assert-Status {
    param([int]$Expected, [int]$Actual, [string]$Description)
    if ($Expected -ne $Actual) {
        throw "$Description`: expected HTTP $Expected, got $Actual"
    }
    Write-Host "    ok: $Description (HTTP $Actual)"
}

function Assert-Contains {
    param([string]$Needle, [string]$Haystack, [string]$Description)
    if (-not $Haystack.Contains($Needle)) {
        throw "$Description`: expected body to contain '$Needle', got '$Haystack'"
    }
    Write-Host "    ok: $Description (contains '$Needle')"
}

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$RepoRoot  = Split-Path -Parent $ScriptDir

Push-Location $RepoRoot
try {
    Invoke-Step "Building Docker image $ImageName" {
        docker build -f dockerfile -t $ImageName .
    }

    Invoke-Step "Starting container $ContainerName (host port $HostPort -> 8080)" {
        docker rm -f $ContainerName 2>$null | Out-Null
        docker run -d --name $ContainerName -p "${HostPort}:8080" $ImageName
    }

    Invoke-Step "Waiting for /api/v1/health" {
        $deadline = (Get-Date).AddSeconds(60)
        $ok = $false
        while ((Get-Date) -lt $deadline) {
            try {
                $resp = Invoke-WebRequest -Uri "$Base/api/v1/health" -TimeoutSec 2 -ErrorAction Stop
                if ($resp.StatusCode -eq 200 -and $resp.Content -match "Healthy") {
                    $ok = $true
                    break
                }
            } catch { }
            Start-Sleep -Seconds 1
        }
        if (-not $ok) {
            Write-Host "Container logs:"
            docker logs $ContainerName
            throw "Server did not become healthy within 60s"
        }
        Write-Host "    healthy"
    }

    Invoke-Step "Testing API: create, read, list, update, delete" {
        # CREATE (POST) - new flag
        $r = Invoke-WebRequest -Method Post -Uri "$Base/api/v1/feature_flags/new-feature" -Body "enabled" -TimeoutSec 5
        Assert-Status 202 $r.StatusCode "POST new flag returns 202 Accepted"

        # READ (GET single)
        $r = Invoke-WebRequest -Method Get -Uri "$Base/api/v1/feature_flags/new-feature" -TimeoutSec 5
        Assert-Status 200 $r.StatusCode "GET flag returns 200"
        Assert-Contains "enabled" $r.Content "GET flag body"

        # READMISSING - safe 404
        try {
            Invoke-WebRequest -Method Get -Uri "$Base/api/v1/feature_flags/does-not-exist" -TimeoutSec 5 -ErrorAction Stop | Out-Null
            throw "GET missing flag should have been 404"
        } catch {
            $status = [int]$_.Exception.Response.StatusCode
            Assert-Status 404 $status "GET missing flag returns 404"
        }

        # CREATE duplicate -> 409
        try {
            Invoke-WebRequest -Method Post -Uri "$Base/api/v1/feature_flags/new-feature" -Body "other" -TimeoutSec 5 -ErrorAction Stop | Out-Null
            throw "POST existing flag should have been 409"
        } catch {
            $status = [int]$_.Exception.Response.StatusCode
            Assert-Status 409 $status "POST duplicate returns 409 Conflict"
        }

        # LIST
        $r = Invoke-WebRequest -Method Get -Uri "$Base/api/v1/feature_flags" -TimeoutSec 5
        Assert-Status 200 $r.StatusCode "GET list returns 200"
        Assert-Contains "new-feature" $r.Content "GET list contains the flag"

        # UPDATE (PUT)
        $r = Invoke-WebRequest -Method Put -Uri "$Base/api/v1/feature_flags/new-feature" -Body "disabled" -TimeoutSec 5
        Assert-Status 202 $r.StatusCode "PUT existing flag returns 202 Accepted"

        $r = Invoke-WebRequest -Method Get -Uri "$Base/api/v1/feature_flags/new-feature" -TimeoutSec 5
        Assert-Contains "disabled" $r.Content "GET flag reflects update"

        # UPDATE missing -> 409
        try {
            Invoke-WebRequest -Method Put -Uri "$Base/api/v1/feature_flags/ghost" -Body "x" -TimeoutSec 5 -ErrorAction Stop | Out-Null
            throw "PUT missing flag should have been 409"
        } catch {
            $status = [int]$_.Exception.Response.StatusCode
            Assert-Status 409 $status "PUT missing flag returns 409 Conflict"
        }

        # DELETE
        $r = Invoke-WebRequest -Method Delete -Uri "$Base/api/v1/feature_flags/new-feature" -TimeoutSec 5
        Assert-Status 200 $r.StatusCode "DELETE flag returns 200"

        # GET after delete -> 404
        try {
            Invoke-WebRequest -Method Get -Uri "$Base/api/v1/feature_flags/new-feature" -TimeoutSec 5 -ErrorAction Stop | Out-Null
            throw "GET deleted flag should have been 404"
        } catch {
            $status = [int]$_.Exception.Response.StatusCode
            Assert-Status 404 $status "GET deleted flag returns 404"
        }
    }

    Invoke-Step "Testing UI is served at /" {
        $r = Invoke-WebRequest -Method Get -Uri "$Base/" -TimeoutSec 5
        Assert-Status 200 $r.StatusCode "GET / returns 200"
        if ($r.Content.Length -lt 50) {
            throw "UI page looks too short: $($r.Content.Length) chars"
        }
        Write-Host "    ok: UI body length = $($r.Content.Length)"
    }

    Write-Host ""
    Write-Host "All integration tests passed."
    exit 0
}
catch {
    Write-Host ""
    Write-Host "INTEGRATION TEST FAILED: $_"
    Write-Host ""
    Write-Host "Container logs:"
    docker logs $ContainerName
    exit 1
}
finally {
    docker rm -f $ContainerName 2>$null | Out-Null
    Pop-Location
}