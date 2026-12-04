param(
    [ValidateSet('runtime', 'cpu', 'cold')][string]$Mode = 'runtime',
    [string]$Output,
    [ValidateRange(1, 1024)][int]$GOMAXPROCS = 32,
    [ValidateRange(1, 1000000)][int]$FixedIterations = 128,
    [string]$Scenario = (Join-Path $PSScriptRoot 'scenario.json')
)

$ErrorActionPreference = 'Stop'
if ([Environment]::OSVersion.Platform -ne [PlatformID]::Win32NT) {
    throw 'Packet-flow measurements require Windows amd64.'
}
if ($Mode -eq 'cold' -and $PSBoundParameters.ContainsKey('Scenario')) {
    throw 'Cold mode uses its Go fixture; -Scenario applies only to runtime and cpu.'
}
if ($Mode -ne 'cold' -and $PSBoundParameters.ContainsKey('FixedIterations')) {
    throw '-FixedIterations applies only to cold mode.'
}

$repository = Split-Path (Split-Path $PSScriptRoot -Parent) -Parent
$simulator = Join-Path $repository 'simulator'
if (-not $Output) {
    $stamp = [DateTime]::UtcNow.ToString('yyyyMMddTHHmmssfffZ')
    $Output = Join-Path $repository "benchmarks/results/$stamp-$Mode-p$GOMAXPROCS"
}
$directory = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($Output)
if (Test-Path -LiteralPath $directory) { throw "Refusing existing output: $directory" }
$scenarioPath = $null
if ($Mode -ne 'cold') { $scenarioPath = (Resolve-Path -LiteralPath $Scenario).Path }
New-Item -ItemType Directory -Path (Split-Path $directory -Parent) -Force | Out-Null
New-Item -ItemType Directory -Path $directory | Out-Null

$utf8 = New-Object System.Text.UTF8Encoding($false)
$binary = Join-Path $directory 'packet.test.exe'
$buildArguments = @('test', '-c', '-o', $binary, './internal/experiment/simulation')
$testArguments = @('-test.count=1', '-test.timeout=120s')
switch ($Mode) {
    'runtime' { $testArguments += @('-test.run=^TestPacketRuntime$', '-test.v') }
    'cpu' { $testArguments += @('-test.run=^TestPacketCPUProfile$', '-test.v') }
    'cold' {
        $testArguments += @('-test.run=^$', '-test.bench=^BenchmarkPacketFlowColdCache$',
            "-test.benchtime=$($FixedIterations)x", '-test.benchmem')
    }
}
$environmentNames = @('GOMAXPROCS', 'GOGC', 'GOMEMLIMIT', 'GOAMD64', 'GOFLAGS',
    'GOCACHE', 'LB_PACKET_RUNTIME_DIRECTORY')
$previousEnvironment = @{}
foreach ($name in $environmentNames) {
    $previousEnvironment[$name] = [Environment]::GetEnvironmentVariable($name, 'Process')
}
$metadata = [ordered]@{
    mode = $Mode; complete = $false; startedAtUTC = [DateTime]::UtcNow.ToString('o')
    repository = $repository; output = $directory
    build = @{ executable = 'go'; arguments = $buildArguments; cwd = $simulator }
    run = @{ executable = $binary; arguments = $testArguments; cwd = $simulator }
    sourceHashCommand = @('node', (Join-Path $PSScriptRoot 'summarize.mjs'), 'prepare', $directory)
    gomaxprocs = $GOMAXPROCS; fixedIterations = $(if ($Mode -eq 'cold') { $FixedIterations } else { $null })
    scenarioSource = $scenarioPath; scenarioSHA256 = $null; binarySHA256 = $null
    runnerAffinityHex = ([Diagnostics.Process]::GetCurrentProcess().ProcessorAffinity.ToInt64()).ToString('x')
    pinPolicy = 'Model OS thread uses the lowest allowed process-affinity bit; Go runtime threads retain process affinity.'
    environment = $null; buildExitCode = $null; runExitCode = $null; error = $null
}

Push-Location -LiteralPath $simulator
try {
    $env:GOMAXPROCS = [string]$GOMAXPROCS
    $env:GOGC = '100'
    $env:GOMEMLIMIT = 'off'
    $env:GOAMD64 = 'v1'
    $env:GOFLAGS = ''
    $env:GOCACHE = Join-Path $repository '.repo-backups/go-build-e8'
    $env:LB_PACKET_RUNTIME_DIRECTORY = $(if ($Mode -eq 'cold') { $null } else { $directory })
    $metadata.environment = @{}
    foreach ($name in $environmentNames) {
        $metadata.environment[$name] = [Environment]::GetEnvironmentVariable($name, 'Process')
    }
    if ($scenarioPath) {
        Copy-Item -LiteralPath $scenarioPath -Destination (Join-Path $directory 'scenario.json')
        $metadata.scenarioSHA256 = (Get-FileHash -LiteralPath (Join-Path $directory 'scenario.json') -Algorithm SHA256).Hash.ToLowerInvariant()
    }

    $goEnvironment = & go env -json GOOS GOARCH GOVERSION GOFLAGS GOAMD64 GOCACHE GOTOOLCHAIN
    if ($LASTEXITCODE -ne 0) { throw 'Go environment inspection failed.' }
    [IO.File]::WriteAllText((Join-Path $directory 'go-env.json'), ($goEnvironment -join "`n") + "`n", $utf8)
    $settings = ($goEnvironment -join "`n") | ConvertFrom-Json
    if ($settings.GOOS -ne 'windows' -or $settings.GOARCH -ne 'amd64') {
        throw 'Packet-flow measurements require a native Windows amd64 Go toolchain.'
    }
    & node (Join-Path $PSScriptRoot 'summarize.mjs') prepare $directory
    if ($LASTEXITCODE -ne 0) { throw 'Source capture failed.' }

    # Compile once before the helper starts its measurement clocks.
    & go @buildArguments 2>&1 | Tee-Object -FilePath (Join-Path $directory 'build.log')
    $metadata.buildExitCode = $LASTEXITCODE
    if ($metadata.buildExitCode -ne 0) { throw "Test binary build failed: $($metadata.buildExitCode)" }
    $metadata.binarySHA256 = (Get-FileHash -LiteralPath $binary -Algorithm SHA256).Hash.ToLowerInvariant()
    $binaryVersion = & go version -m $binary
    if ($LASTEXITCODE -ne 0) { throw 'Binary version inspection failed.' }
    [IO.File]::WriteAllText((Join-Path $directory 'go-version-m.txt'), ($binaryVersion -join "`n") + "`n", $utf8)
    & node (Join-Path $PSScriptRoot 'summarize.mjs') verify $directory
    if ($LASTEXITCODE -ne 0) { throw 'Sources changed while building.' }

    & $binary @testArguments 2>&1 | Tee-Object -FilePath (Join-Path $directory 'run.log')
    $metadata.runExitCode = $LASTEXITCODE
    if ($metadata.runExitCode -ne 0) { throw "Packet-flow $Mode failed: $($metadata.runExitCode)" }
    & node (Join-Path $PSScriptRoot 'summarize.mjs') verify $directory
    if ($LASTEXITCODE -ne 0) { throw 'Sources changed during measurement.' }
    [IO.File]::WriteAllText((Join-Path $directory 'metadata.json'), ($metadata | ConvertTo-Json -Depth 8) + "`n", $utf8)
    & node (Join-Path $PSScriptRoot 'summarize.mjs') $Mode $directory
    if ($LASTEXITCODE -ne 0) { throw 'Measurement summary failed validation.' }
    $metadata.complete = $true
    Write-Output "Packet-flow $Mode complete: $directory"
} catch {
    $metadata.error = $_.Exception.Message
    throw
} finally {
    $metadata.endedAtUTC = [DateTime]::UtcNow.ToString('o')
    try {
        [IO.File]::WriteAllText((Join-Path $directory 'metadata.json'), ($metadata | ConvertTo-Json -Depth 8) + "`n", $utf8)
    } finally {
        foreach ($name in $environmentNames) {
            [Environment]::SetEnvironmentVariable($name, $previousEnvironment[$name], 'Process')
        }
        Pop-Location
    }
}
